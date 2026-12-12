import http from 'k6/http';
import { check } from 'k6';
import exec from 'k6/execution';

const BASE_URL = 'http://localhost:3333';
const LEVELS = [1, 5, 15, 30, 60];
// const LEVELS = [15, 18, 21, 24, 27, 28, 29]; // <- для выяснения, какой максимальный RPS можем получить (теста 2)

const HOLD = 25; // Время поддержания постоянной интенсивности нагрузки (в секундах)
const RAMP = 1;  // Время перехода от предыдущей интенсивности нагрузки к следующей (в секундах)

const ENDPOINTS = ['quotes', 'read_ratings', 'pizza', 'write_rating'];



function makeScenario(fn, multiplier, preAllocatedVUs, maxVUs) {
  const stages = [];

  for (let i = 0; i < LEVELS.length; i++) {
    const target = LEVELS[i] * multiplier;
    // На первой ступени переход не требуется, так как ее задаем через startRate
    if (i > 0)
      stages.push({ 
        duration: `${RAMP}s`, target: target 
      });

    stages.push({
      duration: `${HOLD}s`, target: target
    });
  }
  // Фактически за RAMP секунд переходим к следующему target и затем поддерживаем интенсивность HOLD секунд

  return {
      // Хотим управляемо повышать входящую нагрузку независимо от замедления сервера,
      // позволяя k6 самому создавать новых VU
      executor: 'ramping-arrival-rate',

      // Передаем название функции, что будем выполнять каждую итерацию
      exec: fn,

      // Начальная интенсивность
      startRate: LEVELS[0] * multiplier,

      // Интенсивность измеряется в итерациях за секунду
      timeUnit: '1s',

      // Сразу создаем какое-то количество VU, позволяя k6 создать не более maxVUs
      preAllocatedVUs: preAllocatedVUs,
      maxVUs: maxVUs,

      stages: stages,

      // После окончания duration k6 перестаёт запускать новые итерации,
      // но предоставляет уже выполняющимся итерациям время на завершение
      gracefulStop: '20s',
  };
}

// Задаем целевые SLO для всех запросов за весь тест
const thresholds = {
  http_req_duration: ['p(95)<150', 'p(99)<300'],
  http_req_failed: ['rate<0.01'],
  checks: ['rate>0.99'],
  dropped_iterations: ['count==0'],
};

// Thresholds для отдельных ступеней
// Нам необходимо узнать на какой именно ступени перестали выполняться SLO
for (let i = 0; i < LEVELS.length; i++) {
  const phase = `s${i + 1}`;
  
  // Прежние thresholds для отдельной ступени
  thresholds[`http_req_duration{phase:${phase}}`] = ['p(95)<150', 'p(99)<300'];
  thresholds[`http_req_failed{phase:${phase}}`] = ['rate<0.01'];
  thresholds[`checks{phase:${phase}}`] = ['rate>0.99'];

  // Это условие всегда истинно, мы его добавляем, чтобы k6 вывел соответствующую статистику и мы узнали
  // RPS для конкретной ступени
  thresholds[`http_reqs{phase:${phase}}`] = ['count>=0'];
  
  // Хотим получить статистику времени ответа не только по каждой ступени, но и по каждому эндпоинту внутри неё
  // Хотим определить какой endpoint первым начал деградировать
  for (const endpoint of ENDPOINTS) {
    thresholds[`http_req_duration{phase:${phase},endpoint:${endpoint}}`] = ['p(95)>=0'];
  }
}

// Настраиваем три сценария
export const options = {
    // Все три сценария работают одновременно, соотношение 4 : 2 : 1
    // Берем VU с запасом
    scenarios: {
        quotes: makeScenario('readQuotes', 4, 40, 200),
        ratings: makeScenario('readRatings', 2, 30, 120),
        write: makeScenario('createAndRate', 1, 40, 180),
    },
    // Условия успешности теста
    thresholds: thresholds,
    // Какие статистические показатели выводить в итоговом отчете
    summaryTrendStats: ['med', 'p(95)', 'p(99)', 'max'],
};

// Определяем к какой ступени относится конкретный запрос, основываясь на прошедшем времени
function currentPhase() {
  // Количество секунд с начала сценария
  const elapsed = (Date.now() - exec.scenario.startTime) / 1000;
  
  // Определяем на какой ступени находимся
  const cycle = HOLD + RAMP;
  const i = Math.floor(elapsed / cycle);
  
  // На случай если ступени кончились и находимся в gracefulStop
  if (elapsed >= LEVELS.length * cycle - RAMP)
    return 'tail';

  // На случай, если в переходном периоде
  if (elapsed - i * cycle >= HOLD)
    return 'ramp';
  
  // Возвращаем название ступени
  return `s${i + 1}`;
}



// Случайное целое число от min до max
function randomInt(min, max) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

// Прежняя функция для разборки json с контролем над исключениями
function jsonOrNull(res) {
  try {
      return res.json();
  } catch (_) {
      return null;
  }
}

function positiveId(id) {
  return Number.isInteger(id) && id > 0;
}



const STATUS_200 = http.expectedStatuses(200);
const STATUS_201 = http.expectedStatuses(201);

// Универсальная функция отправки запроса
// method:    GET или POST
// path:      Путь запроса, например /api/pizza
// endpoint:  Название операции для группировки метрик
// expected:  Ожидаемый HTTP-статус
// validBody: Функция проверки JSON
// token:     Токен авторизации или null
// payload:   Объект тела запроса или null (если GET запрос)
// phase:     Необязательное название фазы теста
function request(method, path, endpoint, expected, validBody, token, payload, phase) {
    // Для группировки метрик
    const tags = {
      endpoint: endpoint,
      phase: phase || currentPhase()
    };

    const headers = {
      'Content-Type': 'application/json'
    };

    if (token)
      headers.Authorization = `Token ${token}`;

    const res = http.request(
      method,
      `${BASE_URL}${path}`,
      payload === null ? null : JSON.stringify(payload),
      {
        headers: headers,
        tags: tags,
        timeout: '10s',
        redirects: 0,
        // В соответствии с API в случае успеха получаем либо 200, либо 201 
        // Проверяем считается ли HTTP-запрос ошибочным для метрики http_req_failed
        responseCallback: expected === 201 ? STATUS_201 : STATUS_200,
        // Это нужно потому, что по умолчанию k6 считает успешными все HTTP-статусы от 200 до 399
        // Если мы ожидали 201, а пришел 200 - это ошибка
      }
    );

    const body = jsonOrNull(res);
    const ok = check(res, {
      [`${endpoint}: status ${expected}`]: (r) => r.status === expected,
      [`${endpoint}: valid body`]: () => body !== null && validBody(body),
    }, tags);

    return {
      ok: ok,
      body: body 
    };
}



// Функция, вызываемая один раз перед основной нагрузкой
export function setup() {
  // При повторной регистрации существующего пользователя сервер возвращает ошибку, поэтому создаем нового
  const username = `load_${Date.now()}_${randomInt(1000, 9999)}`;
  // В quickpizza стоит ограничение в 32 символа на длину username - такое имя ей удовлетворяет

  const credentials = {
    username: username,
    password: 'local-load-test-password'
  };

  // Производим регистрацию нового пользователя
  // Ожидаем 201, правильный username и положительное числовое ID
  const reg = request(
    'POST', '/api/users', 'register', 201,
    (b) => b.username === username && positiveId(b.id),
    null, credentials, 'setup'
  );
  
  // Все дальнейшие тесты зависят от этой регистрации, поэтому при ошибке можем только метнуть исключение
  if (!reg.ok)
    throw new Error('Registration failed');
  
  // Логинимся, чтобы получить токен, который будем отправлять в запросах
  const login = request(
    'POST', '/api/users/token/login', 'login', 200,
    // В исходниках задано, что токен имеет длину 16
    (b) => typeof b.token === 'string' && b.token.length === 16,
    null, credentials, 'setup'
  );

  if (!login.ok)
    throw new Error('Login failed');
  
  return {
    token: login.body.token
  };
}



// Сценарии тестирования:

// Один GET запрос к /api/quotes
export function readQuotes() {
  // Если итерация первая, то логируем
  if (exec.scenario.iterationInTest === 0)
    console.log(
      `Scenario start: ${
        new Date(exec.scenario.startTime).toISOString()
      }`
    );

  
  request(
    'GET', '/api/quotes', 'quotes', 200,
    // Ожидаем массив ненулевой длины, также как в smoke.js
    // То что тело нунулевое проверяется по умолчанию в функции request
    (b) => Array.isArray(b.quotes) && b.quotes.length > 0,
    null, null
  );
}

// Один GET-запрос к /api/ratings
export function readRatings(data) {
  request(
    'GET', '/api/ratings', 'read_ratings', 200,
    // Ожидаем список оценок пользователя, либо null, если их нет
    (b) => Array.isArray(b.ratings) || b.ratings === null,
    data.token, null
  );
}

// Генерация пиццы и последующая запись оценки: POST /api/pizza и POST /api/pizza
export function createAndRate(data) {
  const restrictions = {
    maxCaloriesPerSlice: randomInt(400, 1200),
    mustBeVegetarian: Math.random() < 0.5,
    minNumberOfToppings: 2,
    maxNumberOfToppings: randomInt(2, 6),
  };
  
  const pizza = request(
    'POST', '/api/pizza', 'pizza', 200,
    (b) => b.pizza != null && positiveId(b.pizza.id) &&
           typeof b.pizza.name === 'string' && Array.isArray(b.pizza.ingredients),
    data.token, restrictions
  );
  
  // Если сервер вернул что-то не то, то не должны добавлять еще одну ошибку,
  // отправляя запрос записи оценки
  if (!pizza.ok)
    return;
  
  const pizzaId = pizza.body.pizza.id;
  const stars = randomInt(1, 5);
  request(
    'POST', '/api/ratings', 'write_rating', 201,
    (b) => positiveId(b.id) && b.pizza_id === pizzaId && b.stars === stars,
    data.token,
    {
      pizza_id: pizzaId,
      stars: stars 
    }
  );
}

import http from 'k6/http';
import { check } from 'k6';

const BASE_URL = 'http://localhost:3333';

// Так как при невалидном json может вылететь исключение
function jsonOrNull(res) {
  try {
    return res.json();
  } catch (_) {
    return null;
  }
}

export default function () {
  const res = http.get(`${BASE_URL}/api/quotes`);
  const body = jsonOrNull(res);

  check(res, {
    // Сначала идет название проверки, потом сама проверка
    // Неуспешная проверка не останавливает выполнение сценария
    'quotes: status 200': (r) => r.status === 200,
    'quotes: non-empty array': () =>
      body !== null &&
      Array.isArray(body.quotes) &&
      body.quotes.length > 0,
  });
}

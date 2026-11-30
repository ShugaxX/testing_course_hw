package pages

import "github.com/mxschmitt/playwright-go"

type LoginPage struct {
	page         playwright.Page
	username     playwright.Locator
	password     playwright.Locator
	Status       playwright.Locator
	LogInButton  playwright.Locator
	LogOutButton playwright.Locator
}

func NewLoginPage(page playwright.Page) *LoginPage {
	return &LoginPage{
		page: page,

		// placeholder - текст-подсказка внутри поля ввода, пока оно пустое
		// id у данного поля динамически меняется, как и у остальных
		// <input class="form-control" type="text" placeholder="User Name" name="UserName" id="...">
		username: page.GetByPlaceholder("User Name"),

		// Ищем тег <input name="Password">
		// <input class="form-control" type="password" placeholder="********" name="Password" id="...">
		password: page.Locator(`input[name="Password"]`),

		// Текст над полем с вводом имени ("User logged out.", "Invalid username/password", "Welcome, {User}!")
		// Ищем по id="loginstatus"
		// <label class="text-info" id="loginstatus">User logged out.</label>
		Status: page.Locator("#loginstatus"),

		// Ищем кнопку для входа в аккаунт (кнопка по умолчанию имеет role="button")
		// <button class="btn btn-primary" type="button" id="login" onclick="Login()">Log In</button>
		LogInButton: page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Log In", Exact: playwright.Bool(true)}),

		// Ищет кнопку выхода
		// <button class="btn btn-primary" type="button" id="login" onclick="Login()">Log Out</button>
		LogOutButton: page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Log Out", Exact: playwright.Bool(true)}),
	}
}

func (p *LoginPage) Open() error {
	// Открываем нужный сайт и дожидаемся разбора HTML
	_, err := p.page.Goto("/sampleapp", playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateDomcontentloaded})
	return err
}

func (p *LoginPage) Login(username, password string) error {
	// Заполняем поле с именем пользователя
	if err := p.username.Fill(username); err != nil {
		return err
	}

	// Заполняем пароль
	if err := p.password.Fill(password); err != nil {
		return err
	}

	// Если смогли успешно заполнить - кликаем на кнопку
	return p.LogInButton.Click()
}

func (p *LoginPage) Logout() error {
	return p.LogOutButton.Click()
}

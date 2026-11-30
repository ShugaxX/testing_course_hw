package pages

import "github.com/mxschmitt/playwright-go"

type AJAXPage struct {
	page    playwright.Page
	trigger playwright.Locator
	Result  playwright.Locator
}

func NewAJAXPage(page playwright.Page) *AJAXPage {
	return &AJAXPage{
		page: page,
		// Кнопка, инициирующая AJAX
		// <button class="btn btn-primary" type="button" id="ajaxButton" onclick="LoadLabel()">Button Triggering AJAX Request</button>
		trigger: page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Button Triggering AJAX Request"}),

		// Обработчик запроса добавляет абзац в изначально пустой блок #content
		// <div id="content">
		// 	<p class="bg-success">Data loaded with AJAX get request.</p>
		// </div>
		Result: page.Locator("#content").GetByRole("paragraph"),
	}
}

func (p *AJAXPage) Open() error {
	_, err := p.page.Goto("/ajax", playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateDomcontentloaded})
	return err
}

func (p *AJAXPage) RequestData() error {
	return p.trigger.Click()
}

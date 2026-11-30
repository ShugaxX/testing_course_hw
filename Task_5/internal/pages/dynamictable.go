package pages

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mxschmitt/playwright-go"
)

type DynamicTablePage struct {
	page    playwright.Page
	table   playwright.Locator
	Summary playwright.Locator
}

func NewDynamicTablePage(page playwright.Page) *DynamicTablePage {
	return &DynamicTablePage{
		page: page,

		// Таблица, объявлена не как <table>, а как <div role="table">
		// <div role="table" aria-label="Tasks" aria-describedby="table_desc">
		table: page.GetByRole("table", playwright.PageGetByRoleOptions{Name: "Tasks", Exact: playwright.Bool(true)}),

		// В задаче просят сравнить значение в таблице (строки и столбцы, которой меняют свое положение от запуска к запуску)
		// с значением в отдельном блоке снизу:
		// <p class="bg-warning">Chrome CPU: 9.5%</p>
		Summary: page.Locator("p.bg-warning"),
	}
}

func (p *DynamicTablePage) Open() error {
	_, err := p.page.Goto("/dynamictable", playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateDomcontentloaded})
	return err
}

// Перезагрузка страницы
func (p *DynamicTablePage) Reload() error {
	_, err := p.page.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateDomcontentloaded})
	return err
}

// Поиск ячейки на пересечении строки process и столбца CPU
func (p *DynamicTablePage) CPU(process string) (string, error) {
	// Ищем столбец с именем CPU
	headers, err := p.table.GetByRole("columnheader").AllInnerTexts()
	if err != nil {
		return "", err
	}
	index := slices.Index(headers, "CPU")
	if index == -1 {
		return "", fmt.Errorf("столбец CPU отсутствует среди заголовков %v", headers)
	}

	// Например в случае process = "Chrome" найдем <span role="cell">Chrome</span>
	nameCell := p.page.GetByRole("cell", playwright.PageGetByRoleOptions{Name: process, Exact: playwright.Bool(true)})

	// Находим соответствующую строчку
	row := p.table.GetByRole("row").Filter(playwright.LocatorFilterOptions{Has: nameCell})

	// Берем ячейку с CPU из полученной строчки
	value, err := row.GetByRole("cell").Nth(index).InnerText()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

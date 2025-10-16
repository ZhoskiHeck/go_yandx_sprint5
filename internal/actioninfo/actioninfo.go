package actioninfo

import (
	"fmt"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		// Парсим данные
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка парсинга данных '%s' (элемент %d): %v\n", data, i, err)
			continue
		}

		// Получаем информацию об активности
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка получения информации для данных '%s' (элемент %d): %v\n", data, i, err)
			continue
		}

		// Выводим информацию с разделителем
		fmt.Print(info)
	}
}

package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает обработку данных об активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info выводит сведения о каждом корректном элементе набора данных.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("ошибка разбора данных: %v", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка получения информации: %v", err)
			continue
		}
		fmt.Print(info)
	}
}

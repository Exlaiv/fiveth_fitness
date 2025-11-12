// actioninfo реализует вывод общей информации обо всех тренировках и прогулках.
package actioninfo

import (
	"fmt"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Info вывод информации об активностях.
func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка парсинга данных '%s' (строка %d): %v\n", data, i+1, err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка формирования информации (строка %d): %v\n", i+1, err)
			continue
		}
		fmt.Println(info)
	}
}

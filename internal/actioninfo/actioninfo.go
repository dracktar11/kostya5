package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	ActionInfo() (string, error)
	Parse(datastring string) error
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println("Ошибка парсинга:", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("Ошибка получения информации:", err)
			continue
		}
		fmt.Println(info)
	}
}

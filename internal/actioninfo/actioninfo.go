package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, dataString := range dataset {
		// Парсим данные
		err := dp.Parse(dataString)
		if err != nil {
			log.Println(err)
			continue //  Переходим к следующей итерации цикла - к следующей строке
		}

		// Получаем информацию об активности
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка получения информации о тренировке: %v", err)
		}

		// Выводим информацию
		fmt.Println(info)

	}
}

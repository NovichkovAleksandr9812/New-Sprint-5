package actioninfo

import (
	"log"
	"fmt"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, s := range dataset {
		err := dp.Parse(s)
		if err != nil {
			log.Println(err)
			break
		}
		message, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			break
		}
		fmt.Println(message)
	} 
}

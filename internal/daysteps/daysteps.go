package daysteps

import (
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"errors"
	"time"
	"log"
	"strings"
	"strconv"
	"fmt"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	Personal personaldata.Personal
}

func (ds DaySteps) Print() {
	ds.Personal.Print()
}

func (ds DaySteps) Weight() float64 {
    return ds.Personal.Weight
}

func (ds DaySteps) Height() float64 {
    return ds.Personal.Height
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	arrStrings := strings.Split(datastring, ",")

	if len(arrStrings) != 2 {
		return errors.New("не верное кол-во значений")
	}
		steps, err := strconv.Atoi(arrStrings[0])
		if err != nil {
			log.Println(err)
			return fmt.Errorf("invalid steps format: %w", err)
		}
		if steps <= 0 {
			return errors.New("не верное значение")
		}

		ds.Steps = steps

		time, err := time.ParseDuration(arrStrings[1])
		if err != nil {
			log.Println(err)
			return fmt.Errorf("invalid time format: %w", err)
		}
		if time <= 0 {
			return errors.New("не верное значение")
		}
		
		ds.Duration = time

		return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height())
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight(), ds.Height(), ds.Duration)
	if err != nil {
		return "", err
	}
	message := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return message, nil
}

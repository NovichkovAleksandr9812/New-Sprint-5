package trainings

import (
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strings"
	"log"
	"errors"
	"time"
	"strconv"
	"fmt"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	Personal personaldata.Personal
}

func (t Training) Print() {
	t.Personal.Print()
}

func (t *Training) Parse(datastring string) (err error) {
	arrStrings := strings.Split(datastring, ",")

	if len(arrStrings) != 3 {
		return errors.New("не верное кол-во значений")
	}
		steps, err := strconv.Atoi(arrStrings[0])
		if err != nil {
			log.Println(err)
			return err
		}
		if steps <= 0 {
			return errors.New("не верное значение")
		}

		t.Steps = steps
		t.TrainingType = arrStrings[1]

		time, err := time.ParseDuration(arrStrings[2])
		if err != nil {
			log.Println(err)
			return err
		}
		if time <= 0 {
			return errors.New("не верное значение")
		}
		
		t.Duration = time

		return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var cal float64
	var err error

	if t.TrainingType != "Ходьба" && t.TrainingType != "Бег" {
		return "", errors.New("неизвестный тип тренировки")
	}
	if t.TrainingType == "Бег" {
		cal, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
	}
	if t.TrainingType == "Ходьба" {
		cal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
	}
	
	hours := t.Duration.Hours()

	message := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, hours, distance, speed, cal)
	return message, nil
}

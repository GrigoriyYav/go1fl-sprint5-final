package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// "678,0h50m"
func (ds *DaySteps) Parse(datastring string) (err error) {
	separatedData := strings.Split(datastring, ",")

	if len(separatedData) != 2 {
		return fmt.Errorf("wrong data format")
	}

	steps, err := strconv.Atoi(separatedData[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("steps must be positive")
	}

	duration, err := time.ParseDuration(separatedData[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps < 1 {
		return "", fmt.Errorf("steps must be positive")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	caloriesBurned, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		log.Println(err)
		return "", err
	}

	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, caloriesBurned)

	return info, nil
}

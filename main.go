package main

import (
	"errors"
	"fmt"
	"log"
)

func main() {
	result, err := estimation(120)
	if err != nil {
		log.Fatal("ошибка")
	} else {
		fmt.Println(result)
	}
}

func estimation(scores int) (grade string, err error) {
	switch {
	case scores >= 90 && scores <= 100:
		grade := "A"
		fmt.Println("Ваша оценка : ", grade)
	case scores >= 80 && scores <= 89:
		grade := "B"
		fmt.Println("Ваша оценка : ", grade)
	case scores >= 70 && scores <= 79:
		grade := "C"
		fmt.Println("Ваша оценка : ", grade)
	case scores >= 60 && scores <= 69:
		grade := "D"
		fmt.Println("Ваша оценка : ", grade)
	case scores < 60:
		grade := "F"
		fmt.Println("Ваша оценка : ", grade)
	default:
		err := errors.New("Это число > 100 или < 0")
		return "", err
	}

	return grade, err

}

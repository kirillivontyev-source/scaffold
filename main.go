package main

import (
	"fmt"
	"os"
	"scaffold/templates"
)

func main() {
	//fmt.Println(os.Args)

	if len(os.Args) < 3 {
		fmt.Printf("Нужно заполнить тип проекта и его название:\nДоступные типы проекта: go, 3D")
		os.Exit(1)
	}

	projectType := os.Args[1]
	projectName := os.Args[2]

	//fmt.Printf("%+v\n%+v\n", projectType, projectName)

	switch projectType {
	default:
		fmt.Printf("Типа проекта не найден!\nДоступные типы проекта: go, 3D")
	case "go":
		templates.CreateGoProject(projectName)
	case "3D":
		templates.CreateMotionProject(projectName)

	}
}

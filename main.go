package main

import (
	"bufio"
	"fmt"
	"os"
	"scaffold/templates"
)

var projectType string
var projectName string
var projectPath string

func main() {
	//fmt.Println(os.Args)

	if len(os.Args) < 3 {
		fmt.Println("Путь проекта (подкиньте папку):")
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		projectPath = scanner.Text()

		fmt.Println("Тип проекта (main/shot):")
		fmt.Scanln(&projectType)

		fmt.Println("Название проекта:")
		fmt.Scanln(&projectName)

	} else {

		projectType = os.Args[1]
		projectName = os.Args[2]

	}

	//fmt.Printf("%+v\n%+v\n", projectType, projectName)

	switch projectType {
	default:
		fmt.Printf("Типа проекта не найден!\nДоступные типы проекта: main, shot")
	case "main":
		templates.CreateMainProject(projectPath, projectName)
	case "shot":
		templates.CreateShotProject(projectPath, projectName)

	}

	fmt.Println("Нажми Enter для выхода...")
	fmt.Scanln()
}

package main

import (
	"fmt"
	"os"
	"scaffold/templates"
)

func main() {
	fmt.Println(os.Args)

	projectType := os.Args[1]
	projectName := os.Args[2]

	fmt.Printf("%+v\n%+v\n", projectType, projectName)

	switch projectType {
	case "go":
		templates.CreateGoProject(projectName)
	case "3D":
		templates.CreateMotionProject(projectName)
	}
}

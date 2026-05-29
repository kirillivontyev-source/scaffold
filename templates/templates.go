package templates

import (
	"fmt"
	"log"
	"os"
)

func createFolders(paths []string) {
	for _, path := range paths {
		if err := os.MkdirAll(path, 0755); err != nil {
			log.Fatal(err)
		}
	}
}

func CreateGoProject(name string) {
	paths := []string{
		name + "/cmd",
		name + "/pkg",
		name + "/internal",
	}

	createFolders(paths)

	fmt.Printf("Проект %+v создан", name)
}

func CreateMotionProject(name string) {

	paths := []string{
		name + "/01_Source/Fonts",
		name + "/01_Source/Assets",
		name + "/01_Source/Setups",
		name + "/01_Source/Textures",
		name + "/02_PreProduction",
		name + "/03_Production",
		name + "/04_OUT/to_client",
	}

	createFolders(paths)

	fmt.Printf("Проект %+v создан", name)
}

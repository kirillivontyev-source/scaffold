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

func CreateShotProject(path string, name string) {
	paths := []string{
		path + "/" + name + "/C4D",
		path + "/" + name + "/Comp/Footage",
		path + "/" + name + "/PreRenders",
		path + "/" + name + "/Render",
		path + "/" + name + "/Source",
	}

	createFolders(paths)

	fmt.Printf("Проект %+v создан", name)
}

func CreateMainProject(path string, name string) {

	paths := []string{
		path + "/" + name + "/01_Source/Fonts",
		path + "/" + name + "/01_Source/Assets",
		path + "/" + name + "/01_Source/Setups",
		path + "/" + name + "/01_Source/Textures",
		path + "/" + name + "/02_PreProduction",
		path + "/" + name + "/03_Production",
		path + "/" + name + "/04_OUT/to_client",
	}

	createFolders(paths)

	fmt.Printf("Проект %+v создан", name)
}

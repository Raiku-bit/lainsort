package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type formatos struct {
	pdf string
	mp4 string
	mov string
}

func main() {

	ascii := `
	    =======LAINSORT=======

⠀	⠀⠀⠀⠀⢀⣤⣶⣿⣿⣿⣿⣿⣿⣿⣿⣿⣶⣤⠀⠀⠀⠀⠀⠀
⠀	⠀⠀⠀⢀⣼⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣧⡀⠀⠀⠀⠀
	⠀⠀⠀⢀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠀⠀⠀⠀
	⠀⠀⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇⠀⠀⠀
	⠀⠀⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇⠀⠀⠀
	⠀⠀⠀⠈⢿⣿⣿⠛⠉⠈⠉⣿⣿⣿⠉⠀⠉⠛⣿⣿⡿⠁⠀⠀⠀
	⠀⠀⠀⠀⠈⣿⣿⣀⣀⣀⣴⣿⣿⣿⣦⣀⣀⣠⣿⣿⠁⠀⠀⠀⠀
	⠀⠀⠀⠀⠰⣿⣿⣿⣿⣿⣿⡿⠉⢿⣿⣿⣿⣿⣿⣿⠄⠀⠀⠀⠀
	⠀⠀⠀⠀⠀⠉⠙⠛⢛⣿⣿⣿⣿⣿⣿⣿⡟⠛⠛⠁⠀⠀⠀⠀⠀
	⢴⣿⣿⣷⣄⠀⠀⠀⠸⣿⣿⣿⣿⣿⣿⣿⠇⠀⠀⠀⣠⣾⣿⣿⡆
	⣼⣿⣿⣿⣿⣶⣤⣄⣀⠀⠈⠉⠉⠉⠉⠀⣀⣠⣤⣾⣿⣿⣿⣿⣧
	⠻⠛⠛⠉⠛⠻⢿⣿⣿⣿⣷⣦⣤⣴⣾⣿⣿⣿⡿⠿⠛⠉⠛⠿⠛
	⠀⢀⣀⠀⠀⢀⣀⣬⣽⣿⣿⣿⣿⣿⣿⣿⣯⣥⣀⡀⠀⢀⣀⣀⠀
	⣾⣿⣿⣿⣿⣿⣿⣿⣿⡟⠋⠉⠀⠉⠙⢻⣿⣿⣿⣿⣿⣿⣿⣿⣷
	⠻⠿⣿⣿⣿⡿⠛⠉⠁⠀⠀⠀⠀⠀⠀⠀⠈⠉⠛⣿⣿⣿⡿⠿⠟
	⠀⠀⠈⠛⠛⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⠛⠛⠁⠀⠀
	`

	fmt.Println("\n", ascii)

	extMap := formatos{
		pdf: ".pdf",
		mp4: ".mp4",
		mov: ".mov",
	}

	//create buffer
	reader := bufio.NewReader(os.Stdin)

	//get data user path
	fmt.Print("Folder Path: ")
	rut, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error", err)
		return
	}
	rut = strings.TrimSpace(rut)
	if strings.HasPrefix(rut, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println("Error resolving home directory:", err)
			return
		}
		rut = filepath.Join(home, strings.TrimPrefix(rut, "~/"))
	}
	//create new dir for files
	fmt.Print("Enter the name of the folder you want to create to store the files: ")
	dir, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error create folder ", err)
		return
	}
	dir = strings.TrimSpace(dir)

	//opciones de selecion
	fmt.Print("Formato del archivo: ")
	opctions, err := reader.ReadString('\n')
	opctions = strings.TrimSpace(opctions)

	// destination directory
	destDir := filepath.Join(rut, dir)

	// List files in the directory
	files, err := os.ReadDir(rut)
	if err != nil {
		log.Fatal(err)
	}

	createDir := false

	// browse through listed files
	for _, file := range files {
		//checks
		if file.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(file.Name()))

		var sub string
		switch ext {
		case extMap.pdf:
			if opctions == "pdf" {
				sub = "pdf"
			}

		case extMap.mp4:
			if opctions == "mp4" {
				sub = "Videos"
			}
		case extMap.mov:
			if opctions == "mov" {
				sub = "Mov"
			}
		default:
			fmt.Println("Error no formado no soportado :(")

		}
		if sub == "" {
			continue
		}
		if !createDir {
			if err := os.MkdirAll(destDir, 0o755); err != nil {
				log.Fatal(err)
			}
			createDir = true
		}

		// Let's set up the source and destination directories
		src := filepath.Join(rut, file.Name())
		dest := filepath.Join(destDir, file.Name())

		//check
		if err := os.Rename(src, dest); err != nil {
			log.Printf("error moving %s: %v", file.Name(), err)
			continue
		}

		fmt.Println("PDF moving:", file.Name())
	}

}

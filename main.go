package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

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

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("1 - Ruta Actual")
	fmt.Println("2 - Ingresar Ruta")
	fmt.Print("Selecciona una opción: ")

	seleccion, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("Error leyendo opción: ", err)
	}
	seleccion = strings.TrimSpace(seleccion)

	if seleccion != "1" && seleccion != "2" {
		fmt.Println("Opción inválida.")
		return
	}

	var rut string
	if seleccion == "1" {
		rutActual, err := os.Getwd()
		if err != nil {
			log.Fatal("Error al obtener ruta actual: ", err)
		}
		rut = rutActual
	} else {
		fmt.Print("Folder Path: ")
		inputPath, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Error leyendo ruta: ", err)
		}
		inputPath = strings.TrimSpace(inputPath)

		if strings.HasPrefix(inputPath, "~/") {
			home, err := os.UserHomeDir()
			if err != nil {
				log.Fatal("Error resolviendo directorio home: ", err)
			}
			inputPath = filepath.Join(home, strings.TrimPrefix(inputPath, "~/"))
		}
		rut = inputPath
	}

	fmt.Print("Nombre de la carpeta destino: ")
	dir, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("Error leyendo nombre de carpeta: ", err)
	}
	dir = strings.TrimSpace(dir)
	if dir == "" {
		fmt.Println("El nombre de la carpeta destino no puede estar vacío.")
		return
	}

	fmt.Print("Formato del archivo (pdf, mp4, mov): ")
	opcionFormato, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("Error leyendo formato: ", err)
	}
	opcionFormato = strings.ToLower(strings.TrimSpace(opcionFormato))

	// Validamos antes de recorrer la carpeta
	formatosSoportados := map[string]bool{
		"pdf": true,
		"mp4": true,
		"mov": true,
	}
	if !formatosSoportados[opcionFormato] {
		fmt.Println("Error: formato no soportado :(")
		return
	}

	destDir := filepath.Join(rut, dir)
	files, err := os.ReadDir(rut)
	if err != nil {
		log.Fatal(err)
	}

	createDir := false
	extBuscada := "." + opcionFormato

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(file.Name()))
		if ext != extBuscada {
			continue
		}

		if !createDir {
			if err := os.MkdirAll(destDir, 0o755); err != nil {
				log.Fatal(err)
			}
			createDir = true
		}

		src := filepath.Join(rut, file.Name())
		dest := filepath.Join(destDir, file.Name())

		if err := os.Rename(src, dest); err != nil {
			log.Printf("Error moviendo %s: %v", file.Name(), err)
			continue
		}

		fmt.Printf("[%s] Movido: %s\n", strings.ToUpper(opcionFormato), file.Name())
	}

	if !createDir {
		fmt.Println("No se encontraron archivos con formato", extBuscada)
	}
}

package main

import (
	"encoding/json"
	"fmt"
)

// Definición de la "clase" Animal (struct en Go)
type Animal struct {
	especie        string  // texto
	edad           int     // numérico entero
	Domesticado    bool    // booleano (exportado con mayúscula)
	peso           float64 // numérico decimal
	infoJSON       string  // texto simulando formato JSON
	huellaGenetica []byte  // binario
}

// Constructor (función que crea un objeto Animal)
func NuevoAnimal(especie string, edad int, domesticado bool) Animal {
	return Animal{
		especie:     especie,
		edad:        edad,
		Domesticado: domesticado,
		infoJSON:    `{"tipo":"mamífero","alimentacion":"omnívoro"}`,
	}
}

// Método sin retorno (similar a void)
func (a Animal) EmitirSonido() {
	fmt.Println("El", a.especie, "hace un sonido")
}

// Método con retorno
func (a Animal) GetEdad() int {
	return a.edad
}

// Encapsulación: Get y Set para 'especie'
func (a *Animal) GetEspecie() string {
	return a.especie
}

func (a *Animal) SetEspecie(especie string) {
	a.especie = especie
}

// Función que devuelve información del objeto
func (a Animal) MostrarInfo() string {
	return fmt.Sprintf("Animal: %s, Edad: %d, Domesticado: %t", a.especie, a.edad, a.Domesticado)
}

// Ejemplo de lectura de JSON
func (a Animal) MostrarJSON() {
	var datos map[string]string
	json.Unmarshal([]byte(a.infoJSON), &datos)
	fmt.Println("Datos JSON:", datos)
}

// Ejemplo con tipo binario
func (a *Animal) GuardarHuella(huella []byte) {
	a.huellaGenetica = huella
	fmt.Println("Huella guardada:", a.huellaGenetica)
}

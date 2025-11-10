package main

import (
	"fmt"
)

// Definición de la "clase" Libro (struct en Go)
type Libro struct {
	titulo        string  // texto
	precio        float64 // numérico decimal
	Disponible    bool    // booleano (exportado con mayúscula)
	infoJSON      string  // texto simulando formato JSON
	codigoBinario []byte  // tipo binario
	paginas       int     // numérico entero
}

// Constructor (crea un nuevo Libro)
func NuevoLibro(titulo string, precio float64, disponible bool) Libro {
	return Libro{
		titulo:     titulo,
		precio:     precio,
		Disponible: disponible,
		infoJSON:   `{"editorial":"Planeta","idioma":"Español"}`,
	}
}

// Método VOID sin parámetros
func (l Libro) MostrarTitulo() {
	fmt.Println("Título del libro:", l.titulo)
}

// Método con parámetro y retorno
func (l Libro) CalcularDescuento(porcentaje float64) float64 {
	return l.precio - (l.precio * porcentaje / 100)
}

// Encapsulación: Get y Set para 'titulo'
func (l *Libro) GetTitulo() string {
	return l.titulo
}

func (l *Libro) SetTitulo(titulo string) {
	l.titulo = titulo
}

// Método adicional para mostrar información completa
func (l Libro) MostrarInfo() {
	fmt.Printf("Libro: %s | Precio: %.2f | Disponible: %t\n", l.titulo, l.precio, l.Disponible)
}

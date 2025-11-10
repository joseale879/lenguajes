package main

import (
	"fmt"
)

// Definición de la "clase" Persona (struct en Go)
type Persona struct {
	nombre        string  // texto
	Edad          int     // numérico entero (exportado con mayúscula)
	activo        bool    // booleano (protected ≈ no exportado)
	datosBinarios []byte  // tipo binario
	altura        float64 // numérico decimal
	datosJSON     string  // texto simulando formato JSON
}

// Constructor (crea una nueva Persona)
func NuevaPersona(nombre string, edad int, activo bool) Persona {
	return Persona{
		nombre:    nombre,
		Edad:      edad,
		activo:    activo,
		datosJSON: `{"nombre":"Ana","edad":25}`,
	}
}

// Método VOID sin parámetros
func (p Persona) Saludar() {
	fmt.Println("Hola, soy", p.nombre)
}

// Método con RETURN
func (p Persona) ObtenerEdad() int {
	return p.Edad
}

// Encapsulación: Get y Set para 'nombre'
func (p *Persona) GetNombre() string {
	return p.nombre
}

func (p *Persona) SetNombre(nombre string) {
	p.nombre = nombre
}

// Método adicional para mostrar información
func (p Persona) MostrarInfo() {
	fmt.Printf("Nombre: %s | Edad: %d | Activo: %t\n", p.nombre, p.Edad, p.activo)
}

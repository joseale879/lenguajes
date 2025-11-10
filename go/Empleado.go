package main

import (
	"fmt"
)

// Definición de la "clase" Empleado (struct en Go)
type Empleado struct {
	nombre        string  // texto
	salario       float64 // numérico decimal
	Activo        bool    // booleano (exportado con mayúscula)
	datosJSON     string  // tipo JSON simulado (texto)
	datosBinarios []byte  // tipo binario
	edad          int     // numérico entero
}

// Constructor (crea un nuevo Empleado)
func NuevoEmpleado(nombre string, salario float64, activo bool) Empleado {
	return Empleado{
		nombre:    nombre,
		salario:   salario,
		Activo:    activo,
		datosJSON: `{"cargo":"Analista","area":"Sistemas"}`,
	}
}

// Método sin retorno (void)
func (e Empleado) Trabajar() {
	fmt.Println(e.nombre, "está trabajando...")
}

// Función con retorno (return)
func (e Empleado) CalcularBono() float64 {
	if e.Activo {
		return e.salario * 0.10
	}
	return 0
}

// Encapsulación: Get y Set
func (e *Empleado) GetNombre() string {
	return e.nombre
}

func (e *Empleado) SetSalario(salario float64) {
	e.salario = salario
}

// Método adicional para mostrar información
func (e Empleado) MostrarInfo() {
	fmt.Printf("Empleado: %s | Salario: %.2f | Activo: %t\n", e.nombre, e.salario, e.Activo)
}

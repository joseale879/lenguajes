package main

import (
	"fmt"
)

// Definición de la "clase" Coche (struct en Go)
type Coche struct {
	marca         string  // texto
	modelo        int     // numérico entero
	encendido     bool    // booleano (protected en Java ≈ no exportado en Go)
	velocidad     float64 // numérico decimal
	jsonInfo      string  // texto tipo JSON simulado
	datosBinarios []byte  // tipo binario
}

// Constructor (crea un nuevo Coche)
func NuevoCoche(marca string, modelo int) Coche {
	return Coche{
		marca:     marca,
		modelo:    modelo,
		jsonInfo:  `{"color":"rojo","puertas":4}`,
		encendido: false,
	}
}

// Método sin parámetros (void)
func (c *Coche) Encender() {
	c.encendido = true
	fmt.Println("El coche está encendido.")
}

// Método con parámetros (void)
func (c *Coche) Acelerar(incremento float64) {
	if c.encendido {
		c.velocidad += incremento
		fmt.Println("Velocidad actual:", c.velocidad, "km/h")
	} else {
		fmt.Println("Primero debes encender el coche.")
	}
}

// Método con retorno (función)
func (c Coche) ObtenerVelocidad() float64 {
	return c.velocidad
}

// Encapsulación: Getters y Setters para 'marca'
func (c *Coche) GetMarca() string {
	return c.marca
}

func (c *Coche) SetMarca(marca string) {
	c.marca = marca
}

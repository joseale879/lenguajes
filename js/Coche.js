class Coche {
    // 🔒 Atributos privados reales
    #modelo;
    #velocidad;
    #jsonInfo;
    #datosBinarios;

    // Constructor
    constructor(marca) {
        this.marca = marca;        // público (texto)
        this.#modelo = 0;          // privado (numérico)
        this.encendido = false;    // protegido / público simulado (booleano)
        this.#velocidad = 0.0;     // privado (decimal)
        this.#jsonInfo = "{}";     // privado (JSON simulado)
        this.#datosBinarios = [];  // privado (binario simulado)
    }

    encender() {
    }

    // ⚙️ Método con parámetros (void)
    acelerar(incremento) {
    }

    // ⚙️ Método con retorno (función)
    obtenerVelocidad() {
        return this.#velocidad;
    }

    // 🧩 Getters y Setters (encapsulación)
    get marca() {
        return this._marca;
    }

    set marca(valor) {
        this._marca = valor;
    }
}

// 🧪 Ejemplo de uso
const miCoche = new Coche("Toyota");
class Empleado {
    // 🔒 Atributos privados reales
    #nombre;
    #salario;
    #datosJSON;
    #datosBinarios;
    #edad;

    // Constructor
    constructor(nombre, salario, activo) {
        this.#nombre = nombre;        // texto (privado)
        this.#salario = salario;      // numérico decimal (privado)
        this.activo = activo;         // público (booleano)
        this.#datosJSON = "{}";       // JSON simulado (privado)
        this.#datosBinarios = [];     // binario (privado)
        this.#edad = 0;               // numérico entero (privado)
    }

    // 🛠️ Método sin retorno (void)
    trabajar() {

    }

    // 💰 Método con retorno (función)
    calcularBono() {
        return this.activo ? this.#salario * 0.10 : 0;
    }

    // 🧩 Encapsulación (getters y setters)
    get nombre() {
        return this.#nombre;
    }

    set salario(valor) {
    }

    get salario() {
        return this.#salario;
    }
}

// 🧪 Ejemplo de uso
const empleado1 = new Empleado("Carlos", 2500.0, true);


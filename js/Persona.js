// Clase Persona
class Persona {
    // Atributos privados con #
    #nombre;        // texto (privado)
    edad;           // numérico entero (público)
    _activo;        // booleano (protegido por convención)
    #altura;        // numérico decimal (privado)
    #datosBinarios; // tipo binario (array de bytes simulado)
    #datosJSON;     // tipo JSON (texto simulando estructura JSON)

    // Constructor: inicializa los atributos
    constructor(nombre, edad, activo) {
        this.#nombre = nombre;
        this.edad = edad;
        this._activo = activo;
        this.#altura = 1.70;
        this.#datosBinarios = [0b010101, 0b110011];
        this.#datosJSON = '{"nombre":"Ana","edad":25}';
    }

    // Método VOID sin parámetros
    saludar() {
    }

    // Método con RETURN
    obtenerEdad() {
        return this.edad;
    }

    // Encapsulación con getters y setters
    get nombre() {
        return this.#nombre;
    }

    set nombre(nuevoNombre) {
        this.#nombre = nuevoNombre;
    }
}

// 🧠 Creación de objeto
const persona1 = new Persona("Ana", 25, true);
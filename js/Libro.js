class Libro {
    // 🔒 Atributos privados reales
    #precio;
    #infoJSON;
    #codigoBinario;
    #paginas;

    // Constructor
    constructor(titulo, precio, disponible) {
        this.titulo = titulo;        // protegido/público (texto)
        this.#precio = precio;       // privado (numérico decimal)
        this.disponible = disponible; // público (booleano)
        this.#infoJSON = "{}";       // privado (JSON simulado)
        this.#codigoBinario = [];    // privado (binario simulado)
        this.#paginas = 0;           // privado (numérico entero)
    }

    // 📖 Método VOID sin parámetros
    mostrarTitulo() {
    }

    // 💰 Método con parámetro y retorno (función)
    calcularDescuento(porcentaje) {
    }

    // 🧩 Encapsulación (getters y setters)
    get titulo() {
        return this._titulo;
    }

    set titulo(valor) {

    }
}

// 🧪 Ejemplo de uso
const libro1 = new Libro("Cien años de soledad", 120.0, true);
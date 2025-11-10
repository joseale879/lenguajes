class Animal {
    // 🔒 Atributos privados reales
    #especie;
    #peso;
    #infoJSON;
    #huellaGenetica;

    // Constructor
    constructor(especie, edad, domesticado) {
        this.#especie = especie;        // texto (privado)
        this.edad = edad;               // numérico (público)
        this.domesticado = domesticado; // booleano (público)
        this.#peso = 0.0;               // decimal (privado)
        this.#infoJSON = "{}";          // JSON (privado)
        this.#huellaGenetica = [];      // binario (privado)
    }

    // Método sin retorno (void)
    emitirSonido() {
    }

    // Método con retorno (return)
    getEdad() {
        return this.edad;
    }

    // Encapsulación (getter y setter para #especie)
    get especie() {
        return this.#especie;
    }

    set especie(valor) {
        this.#especie = valor;
    }

    // Función que devuelve información del objeto
    mostrarInfo() {
        return `Animal: ${this.#especie}, Edad: ${this.edad}, Domesticado: ${this.domesticado}`;
    }
}


const perro = new Animal("Perro", 5, true);
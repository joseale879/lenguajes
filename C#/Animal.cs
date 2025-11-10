using System;
using System.Text;

public class Animal
{
    // 🔹 Atributos (con modificadores de acceso y diferentes tipos de datos)
    private string especie;             // texto
    protected int edad;                 // numérico entero
    public bool domesticado;            // booleano
    private string infoJSON;            // tipo texto (formato JSON simulado)
    private byte[] huellaGenetica;      // tipo binario

    // 🔹 Constructor (inicializa los atributos)
    public Animal(string especie, int edad, bool domesticado)
    {
        this.especie = especie;
        this.edad = edad;
        this.domesticado = domesticado;
        this.infoJSON = $"{{\"especie\":\"{especie}\", \"edad\":{edad}}}";
        this.huellaGenetica = Encoding.UTF8.GetBytes("ADN-" + especie);
    }

    // 🔹 Método sin parámetros (void)
    public void EmitirSonido()
    {
        Console.WriteLine($"El {especie} hace un sonido.");
    }

    // 🔹 Método con retorno (return)
    public int ObtenerEdad()
    {
        return edad;
    }

    // 🔹 Encapsulación (get y set)
    public string Especie
    {
        get { return especie; }
        set { especie = value; }
    }

    // 🔹 Función: devuelve información completa (abstracción)
    public string MostrarInfo()
    {
        return $"Animal: {especie}, Edad: {edad}, Domesticado: {domesticado}";
    }
}

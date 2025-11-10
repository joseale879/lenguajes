using System;
using System.Text;

public class Libro
{
    // 🔹 Atributos con diferentes modificadores y tipos
    protected string Titulo;         // texto
    private double Precio;           // numérico decimal
    public bool Disponible;          // booleano
    private string InfoJSON;         // tipo JSON (texto simulado)
    private byte[] CodigoBinario;    // tipo binario (array de bytes)
    private int Paginas;             // numérico entero

    // 🔹 Constructor
    public Libro(string titulo, double precio, bool disponible)
    {
        Titulo = titulo;
        Precio = precio;
        Disponible = disponible;
        Paginas = 0;
        InfoJSON = $"{{\"titulo\":\"{titulo}\", \"precio\":{precio}}}";
        CodigoBinario = Encoding.UTF8.GetBytes("LIBRO-" + titulo);
    }

    // 🔹 Método VOID sin parámetros
    public void MostrarTitulo()
    {
        Console.WriteLine($"Título del libro: {Titulo}");
    }

    // 🔹 Método con parámetro y return
    public double CalcularDescuento(double porcentaje)
    {
        return Precio - (Precio * porcentaje / 100);
    }

    // 🔹 Encapsulación (get y set)
    public string GetTitulo()
    {
        return Titulo;
    }

    public void SetTitulo(string titulo)
    {
        Titulo = titulo;
    }
}

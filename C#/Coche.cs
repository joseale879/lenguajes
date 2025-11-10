using System;
using System.Text;

public class Coche
{
    // 🔹 Atributos (con distintos modificadores y tipos)
    public string Marca;             // texto
    private int Modelo;              // numérico entero
    protected bool Encendido;        // booleano
    private double Velocidad;        // numérico decimal
    private string JsonInfo;         // texto simulando JSON
    private byte[] DatosBinarios;    // tipo binario

    // 🔹 Constructor
    public Coche(string marca, int modelo)
    {
        Marca = marca;
        Modelo = modelo;
        Encendido = false;
        Velocidad = 0.0;
        JsonInfo = $"{{\"marca\":\"{marca}\", \"modelo\":{modelo}}}";
        DatosBinarios = Encoding.UTF8.GetBytes("COCHE-" + marca);
    }

    // 🔹 Método sin parámetros (void)
    public void Encender()
    {
        Encendido = true;
        Console.WriteLine("El coche está encendido.");
    }

    // 🔹 Método con parámetros (void)
    public void Acelerar(double incremento)
    {

    }

    // 🔹 Método con retorno (función)
    public double ObtenerVelocidad()
    {
        return Velocidad;
    }

    // 🔹 Encapsulación (get y set)
    public string GetMarca()
    {
        return Marca;
    }

    public void SetMarca(string marca)
    {
        Marca = marca;
    }
}

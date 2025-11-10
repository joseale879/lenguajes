using System;
using System.Text;

public class Persona
{
    // 🔹 Atributos con diferentes modificadores y tipos
    private string Nombre;           // texto
    public int Edad;                 // numérico entero
    protected bool Activo;           // booleano
    private byte[] DatosBinarios;    // tipo binario (array de bytes)
    private double Altura;           // numérico decimal
    private string DatosJSON;        // tipo JSON simulado

    // 🔹 Constructor
    public Persona(string nombre, int edad, bool activo)
    {
        Nombre = nombre;
        Edad = edad;
        Activo = activo;
        Altura = 1.70;
        DatosJSON = "{\"nombre\":\"Ana\",\"edad\":25}";
        DatosBinarios = Encoding.UTF8.GetBytes("PERSONA-" + nombre);
    }

    // 🔹 Método VOID sin parámetros
    public void Saludar() {

    }

    // 🔹 Método con RETURN
    public int ObtenerEdad()
    {
        return Edad;
    }

    // 🔹 Encapsulación: get y set
    public string GetNombre()
    {
        return Nombre;
    }

    public void SetNombre(string nombre)
    {
        Nombre = nombre;
    }
}

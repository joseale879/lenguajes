using System;
using System.Text;

public class Empleado
{
    // 🔹 Atributos con diferentes modificadores y tipos
    private string Nombre;           // texto
    protected double Salario;        // numérico decimal
    public bool Activo;              // booleano
    private string DatosJSON;        // texto simulando JSON
    private byte[] DatosBinarios;    // tipo binario (array de bytes)
    private int Edad;                // numérico entero

    // 🔹 Constructor
    public Empleado(string nombre, double salario, bool activo)
    {
        Nombre = nombre;
        Salario = salario;
        Activo = activo;
        Edad = 0;
        DatosJSON = $"{{\"nombre\":\"{nombre}\", \"salario\":{salario}}}";
        DatosBinarios = Encoding.UTF8.GetBytes("Empleado-" + nombre);
    }

    // 🔹 Método sin retorno
    public void Trabajar()
    {

    }

    // 🔹 Función con retorno
    public double CalcularBono()
    {
        return Activo ? Salario * 0.10 : 0;
    }

    // 🔹 Encapsulación (get y set)
    public string GetNombre()
    {
        return Nombre;
    }

    public void SetSalario(double salario)
    {
        Salario = salario;
    }
}

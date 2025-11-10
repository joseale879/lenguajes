
public class Empleado {

    private String nombre;          // texto
    protected double salario;       // numérico decimal
    public boolean activo;          // booleano
    private String datosJSON;       // tipo JSON (texto simulando formato)
    private byte[] datosBinarios;   // tipo binario (array de bytes)
    private int edad;   

    public Empleado(String nombre, double salario, boolean activo) {
        this.nombre = nombre;
        this.salario = salario;
        this.activo = activo;
    }

    // Método sin retorno
    public void trabajar() {
    }

    // Función que retorna el bono del empleado
    public double calcularBono() {
        return activo ? salario * 0.10 : 0;
    }

    // Encapsulación
    public String getNombre() {
        return nombre;
    }

    public void setSalario(double salario) {
        this.salario = salario;
    }
}



public class Persona {

    private String nombre;         // texto
    public int edad;               // numérico entero
    protected boolean activo;      // booleano

    private byte[] datosBinarios;  // tipo binario (array de bytes)
    private double altura;

    //Ejemplo de tipos de datos
    private String datosJSON = "{\"nombre\":\"Ana\",\"edad\":25}";
              

    //Constructor (inicializa los atributos)
    public Persona(String nombre, int edad, boolean activo) {
        this.nombre = nombre;
        this.edad = edad;
        this.activo = activo;
    }

    //Método VOID sin parámetros
    public void saludar() {
    }

    //Método con RETURN (devuelve un valor)
    public int obtenerEdad() {
        return edad;
    }

    //Encapsulación: GET y SET para proteger el atributo 'nombre'
    public String getNombre() {
        return nombre;
    }

    public void setNombre(String nombre) {
        this.nombre = nombre;
    }

   
}

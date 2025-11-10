
public class Libro {

    protected String titulo;        // texto
    private double precio;          // numérico decimal
    public boolean disponible;      // booleano
    private String infoJSON;        // tipo JSON (texto simulando datos)
    private byte[] codigoBinario;   // tipo binario (array de bytes)
    private int paginas;  

    public Libro(String titulo, double precio, boolean disponible) {
        this.titulo = titulo;
        this.precio = precio;
        this.disponible = disponible;
    }

    // Método VOID sin parámetros
    public void mostrarTitulo() {
    }

    // Método con parámetro y return
    public double calcularDescuento(double porcentaje) {
        return precio - (precio * porcentaje / 100);
    }

    // Encapsulación
    public String getTitulo() {
        return titulo;
    }

    public void setTitulo(String titulo) {
        this.titulo = titulo;
    }
}

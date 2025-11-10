// Clase Coche
public class Coche {


    public String marca;        // texto
    private int modelo;          // numérico
    protected boolean encendido;   // booleano
    private double velocidad;    // numérico decimal
    private String jsonInfo;     // ejemplo tipo JSON (texto que simula datos)
    private byte[] datosBinarios; // tipo binario


    // ⚙️ Método sin parámetros (void)
    public void encender() {
        encendido = true;
    }

    // ⚙️ Método con parámetros (void)
    public void acelerar(double incremento) {

    }

    // ⚙️ Método con return (función)
    public double obtenerVelocidad() {
        return velocidad;
    }

    // 🧩 Getters y Setters (encapsulación)
    public String getMarca() {
        return marca;
    }

    public void setMarca(String marca) {
        this.marca = marca;
    }



}

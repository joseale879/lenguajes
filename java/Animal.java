
public class Animal {

       private String especie;          // texto
    protected int edad;              // numérico (entero)
    public boolean domesticado;      // booleano
    private double peso;             // numérico (decimal)
    private String infoJSON;         // texto simulando formato JSON
    private byte[] huellaGenetica; 

    public Animal(String especie, int edad, boolean domesticado) {
        this.especie = especie;
        this.edad = edad;
        this.domesticado = domesticado;
    }

    // Método sin retorno
    public void emitirSonido() {
        System.out.println("El " + especie + " hace un sonido");
    }

    // Método con retorno
    public int getEdad() {
        return edad;
    }

    // Encapsulación: acceso controlado a 'especie'
    public String getEspecie() {
        return especie;
    }

    public void setEspecie(String especie) {
        this.especie = especie;
    }

    // Función que devuelve una cadena con información del objeto
    public String mostrarInfo() {
        return "Animal: " + especie + ", Edad: " + edad + ", Domesticado: " + domesticado;
    }
}

<h1 align="center">Sistema de Gestión de Venta de Celulares</h1>

El proyecto esta basado en un sistema de gestion de venta de celulares, dicho
proyecto se ha ido desarrollando y actualizando a lo largo de los proyectos autonomos
1 y 2, anteriormente el sistema funcionaba mediante una consola que le permitia al usuario realizar
diferentes operaciones, de consulta, administración, y la venta de celulares. En esta última etapa del trabajo el sistema fue transformado en una aplicación de servicios Web que permite realizar solicitudes HTTP y dar respuestas en formato JSON

**Estructura del sistema**

 Dividido en 4 paquetes principales se tiene:
  
**1.- Catalogo** Hace la gestión de inventario, las marcas, modelos y las caracteristicas del dispositivo

**2.- Administración** Permite hacer modificaciones, registrar o eliminar dispositivos

**3.- Recomendaciones** Mediante opciones preestablecidas se da sugerencias sobre que dispositivo comprar segun el tipo de uso

**4.- Ventas** Gestiona el carrito, hace el cálculo del total y confirma las compras 

Mediante **main.go** los cuatros paquetes se integran y permite el acceso a las funcionalidades mediante servicios webs, a su vez hay archivos de pruebas que permiten corroborar el funcionamiento de los módulos, los servicios HTTP, y la concurrencia.


**Servicios Web que se implemento**

| Método | Ruta | Funcionalidad |
|---|---|---|
| GET | /marcas | Mostrar marcas disponibles |
| GET | /celulares?marca=Apple | Consultar modelos por marca |
| GET | /celulares/{modelo} | Consultar detalles |
| GET | /recomendaciones?uso=estudio | Recomendar dispositivos |
| POST | /celulares | Registrar un celular |
| PUT | /celulares/{modelo} | Modificar un celular |
| DELETE | /celulares/{modelo} | Eliminar un celular |
| POST | /carrito | Agregar productos |
| GET | /carrito | Consultar carrito y total |
| POST | /compra | Confirmar una compra |
| DELETE | /carrito | Vaciar el carrito |

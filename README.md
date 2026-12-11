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

<h1 align="center"> Mejoras con respecto al Autónomo 2 </h1>

- Se reemplazó el mapa global del inventario por un struct denominado Inventario, que dispone de atributos privados y métodos propios.

- Se modificaron los nombres de los getters, utilizando Marca(), Modelo(), Precio() y Stock(), siguiendo las convenciones del lenguaje Go.

- Se incorporaron comentarios para facilitar la comprensión del código.

- Se mantuvo la interfaz Recomendador y sus tres implementaciones.

- Se incorporaron mecanismos de protección para gestionar el acceso simultáneo a los datos.

- Se implementaron servicios web y pruebas automatizadas.

<h1 align="center"> Justificación de las decisiones técnicas </h1>

- Se decidió mantener la división del sistema en cuatro paquetes para separar las responsabilidades de cada módulo, facilitar el mantenimiento del código y evitar concentrar todas las funcionalidades en un único archivo.

- Se implementaron structs para representar entidades como el celular, el inventario, la administración y el carrito. Los atributos internos del celular y del inventario se mantuvieron privados para evitar que otros módulos modifiquen directamente sus datos sin realizar las validaciones correspondientes.

- Se implementaron structs para representar entidades como el celular, el inventario, la administración y el carrito. Los atributos internos del celular y del inventario se mantuvieron privados para evitar que otros módulos modifiquen directamente sus datos sin realizar las validaciones correspondientes.

- Se mantuvo la interfaz Recomendador porque permite establecer un comportamiento común para las recomendaciones de trabajo, estudio y entretenimiento, utilizando diferentes implementaciones de un mismo método. Esto facilita la incorporación de nuevos tipos de recomendaciones en el futuro.

- Se utilizó un mapa para almacenar los celulares, debido a que permite localizar un dispositivo mediante el nombre de su modelo. Para el carrito se utilizó un slice, puesto que permite almacenar una cantidad variable de productos seleccionados por el usuario.

- Se utilizaron las bibliotecas estándar net/http y encoding/json para implementar los servicios web sin depender de frameworks externos. El formato JSON permite intercambiar información estructurada entre el servidor y las aplicaciones que realizan las solicitudes.

- Se incorporó sync.RWMutex para proteger el inventario, permitiendo realizar varias consultas simultáneas y estableciendo un acceso exclusivo durante las modificaciones. También se utilizó sync.Mutex para proteger las operaciones del carrito. Durante la confirmación de una compra, primero se comprueba la disponibilidad de todos los productos y posteriormente se descuentan las existencias. Ambas operaciones se realizan bajo el mismo bloqueo del inventario, evitando descuentos parciales o ventas superiores al stock disponible.

<h1 align="center"> Pruebas Hechas </h1>

- Para comprobar el funcionamiento del sistema se realizaron pruebas manuales mediante Postman y pruebas automatizadas utilizando las bibliotecas testing y net/http/httptest.

| Tipo de prueba | Resultado |
|---|---|
| Pruebas unitarias de catálogo | 8 superadas |
| Pruebas unitarias de administración | 5 superadas |
| Pruebas unitarias de recomendaciones | 6 superadas |
| Pruebas unitarias de ventas | 9 superadas |
| Pruebas HTTP | 32 solicitudes comprobadas |
| Pruebas de concurrencia | 3 superadas |
| Detector de condiciones de carrera | 5 paquetes superados |
| Análisis estático con go vet | Sin problemas reportados |

<h1 align="center"> Resultados de la concurrencia </h1>

- En la primera prueba se simularon dos compras simultáneas que superaban las existencias disponibles. El sistema aceptó una compra, rechazó la otra y conservó una unidad en el inventario.

- En la segunda prueba se realizaron 40 solicitudes HTTP simultáneas, correspondientes a consultas y modificaciones. Las 40 solicitudes fueron exitosas.

- En la tercera prueba se realizaron diez solicitudes simultáneas para confirmar una misma compra. El sistema confirmó solamente una y rechazó las nueve restantes.

<h1 align="center"> Para ejecutar los pruebas los comandos usados fueron </h1>

- Pruebas generales:

- ./...

- Análisis estático:

- go vet ./...

- Para utilizar el detector de condiciones de carrera en Windows fue necesario habilitar CGO e instalar un compilador GCC compatible mediante MSYS2.

  <h1 align="center"> Limitantes y posibles puntos de mejora  </h1>

  - El sistema almacena la informacion en memoria, una vez que se reinicia el servidor todos estos cambios se pierden.
 
  - El carrito compartido y las recomendaciones están asociadas con modelos establecidos previamente.
 
  - Para el futuro se podria usar una interfaz grafica,base de datos, o un carrito independiente por usuario
 
 <h1 align="center"> Conclusión </h1>

 - Como estudiante el desarrollo de este proyecto me permite unificar todos conocimientos que se adquiere de la asignatura en este trabajo, así también de la actualización del mismo pasado de ser un programa de consola a uno basado en servicios web. En el lado técnico al incorporar los mecanismos de concurrencia y las pruebas automatizadas permite comprobar como se comporta el sistema en situaciones diferentes, como operacion simultanea o errores.             


Avances del Autónomo 2

Para el Autónomo 2 se desarrollaron las funcionalidades planteadas anteriormente, permitiendo que el usuario interactúe con el sistema mediante un menú en la consola.

Estructuras de datos

Maps: Se utilizaron para almacenar los celulares del inventario, facilitando su búsqueda, registro y eliminación.

Slices: Se utilizaron para almacenar los productos del carrito, debido a que la cantidad de productos puede variar.

Structs: Se implementaron para representar los celulares, productos, carrito y tipos de recomendaciones.

Encapsulación

Se establecieron atributos privados y se implementaron métodos getters y setters para consultar y modificar los datos de forma controlada, como el precio y el stock de los celulares.

Interfaces y polimorfismo

Se implementó la interfaz Recomendador, que permite generar diferentes recomendaciones según el uso que el usuario le quiera destinar al dispositivo: trabajo, estudio o entretenimiento.

Manejo de errores

Se agregaron validaciones para controlar situaciones como precios negativos, productos inexistentes, cantidades superiores al stock disponible y compras con el carrito vacío.

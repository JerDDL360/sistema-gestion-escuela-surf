Sistema de Gestión para una Escuela de Surf

Descripción del proyecto

Este proyecto consiste en el desarrollo de un sistema de gestión para una escuela de surf, programado en Go (Golang). Su propósito es organizar la información de alumnos, instructores, clases, reservas y evaluaciones deportivas.

El sistema cuenta con una estructura modular y una API REST que permite consultar información y realizar determinadas operaciones mediante solicitudes HTTP, utilizando respuestas en formato JSON.

Durante su desarrollo se aplicaron conceptos de programación orientada a objetos, validación de datos, manejo de errores y control de concurrencia.

Objetivo

Desarrollar una aplicación que facilite la administración de las actividades de una escuela de surf, permitiendo gestionar sus registros, controlar las reservas y llevar un seguimiento del desempeño deportivo de los alumnos.

Tecnologías utilizadas

- Lenguaje: Go (Golang).
- Versión del módulo: Go 1.22.0.
- API: HTTP REST.
- Formato de intercambio de datos: JSON.
- Pruebas: paquete testing y httptest.
- Control de concurrencia: sync.RWMutex.
- Entorno de desarrollo: Visual Studio Code.
- Control de versiones: Git y GitHub.

Funcionalidades principales

1. Gestión de alumnos

- Registrar alumnos.
- Consultar los alumnos registrados.
- Buscar alumnos mediante su identificador.
- Validar los datos y el nivel de cada alumno.
- Evitar registros con identificadores duplicados.

2. Gestión de instructores

- Registrar instructores.
- Consultar la información de los instructores.
- Validar sus datos.

3. Gestión de clases

- Registrar clases con nombre, fecha y nivel requerido.
- Asignar instructores.
- Establecer el cupo máximo de alumnos.
- Comprobar la disponibilidad y los datos relacionados con cada clase.

4. Gestión de reservas

- Registrar reservas de alumnos en clases.
- Comprobar que el alumno y la clase existan.
- Verificar que el nivel del alumno cumpla los requisitos.
- Evitar reservas duplicadas activas.
- Controlar los cupos disponibles.
- Cancelar reservas y liberar los espacios correspondientes.

5. Seguimiento deportivo

- Registrar evaluaciones de los alumnos.
- Evaluar equilibrio, remada y control de tabla.
- Asignar puntuaciones del 1 al 5.
- Guardar observaciones sobre el desempeño.
- Calcular el promedio de las evaluaciones.

El promedio funciona como referencia del desempeño y no modifica automáticamente el nivel del alumno.

API REST

El proyecto incorpora un servidor HTTP que permite acceder a las operaciones de consulta y al registro de alumnos mediante endpoints.

El servidor se inicia en:

http://localhost:8080

La API utiliza JSON para recibir y devolver información.

### Endpoints disponibles

| Método | Endpoint | Descripción |
|---|---|---|
| GET | /api/health | Comprueba el estado del servidor. |
| GET | /api/alumnos | Consulta todos los alumnos. |
| POST | /api/alumnos | Registra un nuevo alumno. |
| GET | /api/alumnos/{id} | Busca un alumno por ID. |
| GET | /api/instructores | Consulta los instructores. |
| GET | /api/clases | Consulta las clases. |
| GET | /api/reservas | Consulta las reservas. |
| GET | /api/evaluaciones | Consulta las evaluaciones. |
| GET | /api/resumen | Obtiene un resumen general del sistema. |

### Ejemplo de registro de alumno

Para registrar un alumno se realiza una solicitud POST a /api/alumnos, enviando un cuerpo JSON como el siguiente:

{
  "id": 7,
  "nombre": "Valentina",
  "edad": 22,
  "telefono": "0987654327",
  "nivel": "Principiante"
}

La API valida la información antes de registrar el alumno.

Códigos de respuesta

- 200 OK: solicitud de consulta exitosa.
- 201 Created: alumno registrado correctamente.
- 400 Bad Request: datos inválidos o solicitud incorrecta.
- 404 Not Found: alumno no encontrado.
- 409 Conflict: identificador de alumno duplicado.

Estructura del proyecto

sistema-gestion-escuela-surf/
│
├── alumnos/
│   └── alumnos.go
│
├── clases/
│   └── clase.go
│
├── instructores/
│   └── instructor.go
│
├── reservas/
│   └── reserva.go
│
├── seguimiento/
│   └── seguimiento.go
│
├── sistema/
│   ├── sistema.go
│   └── sistema_test.go
│
├── api/
│   ├── servidor.go
│   └── servidor_test.go
│
├── datos_demo.go
├── main.go
├── go.mod
└── README.md

Conceptos de programación aplicados

Durante el desarrollo se utilizaron diferentes conceptos para organizar el código y mantener separadas las responsabilidades:

- Estructuras (struct): representan las entidades principales del sistema.
- Métodos: definen operaciones asociadas a las estructuras.
- Encapsulación: controla el acceso a los datos mediante campos y métodos.
- Interfaces: permiten establecer comportamientos comunes para las entidades.
- Manejo de errores: controla situaciones como datos inválidos, registros duplicados y reservas incorrectas.
- Concurrencia: utiliza mecanismos de sincronización para proteger el acceso simultáneo a los datos.
- Modularidad: separa las funcionalidades en paquetes independientes.

El paquete sistema centraliza la administración de los datos y la comunicación entre los módulos. Por otra parte, el paquete api gestiona las solicitudes HTTP y las respuestas JSON.

Requisitos

Para ejecutar el proyecto se necesita:

- Go 1.22.0 o una versión compatible.
- Git, si se desea clonar el repositorio.
- Una terminal o un entorno de desarrollo como Visual Studio Code.

Instalación y ejecución

1. Clonar el repositorio

git clone https://github.com/JerDDL360/sistema-gestion-escuela-surf.git

2. Entrar en la carpeta

cd sistema-gestion-escuela-surf

3. Ejecutar el proyecto

go run .

Al iniciar, se cargan datos de demostración y el servidor queda disponible en:

http://localhost:8080

Pruebas y verificación

El proyecto incorpora pruebas automatizadas para comprobar diferentes operaciones de la API.

Entre los escenarios evaluados se encuentran:

- Comprobación del estado del servidor.
- Verificación de los endpoints de consulta.
- Registro y búsqueda de alumnos.
- Rechazo de identificadores duplicados.
- Validación de niveles incorrectos.
- Registro simultáneo de varios alumnos.

Para ejecutar las pruebas:

go test ./...

Para comprobar la compilación de todos los paquetes:

go build ./...

Para realizar un análisis estático del código:

go vet ./...

Almacenamiento de información

Actualmente, el sistema utiliza almacenamiento en memoria mediante estructuras de datos tipo map.

Los datos de demostración se cargan al iniciar el servidor. Los registros realizados durante la ejecución se mantienen temporalmente, pero se pierden al detener o reiniciar la aplicación.

El proyecto no utiliza actualmente una base de datos.

Autor

Jeremy Daniel Delgado Lopez

Estudiante de Ingeniería en Ciberseguridad

Universidad Internacional del Ecuador (UIDE)

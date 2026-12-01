
# Sistema de Gestión para una Escuela de Surf

## Descripción del proyecto

Este proyecto consiste en el desarrollo de un sistema de gestión para una escuela de surf, creado en Go (Golang) y ejecutado desde la consola.

Su propósito es organizar la información de los alumnos, instructores, clases, reservas y evaluaciones deportivas, aplicando conceptos de programación orientada a objetos.

El sistema utiliza estructuras, métodos, interfaces, encapsulación y validaciones para organizar sus funcionalidades y controlar las operaciones principales de la escuela.

## Objetivo

Desarrollar una aplicación que permita administrar las actividades principales de una escuela de surf, facilitando el registro de información y el control de las reservas y evaluaciones de los alumnos.

## Tecnologías utilizadas

- **Lenguaje:** Go (Golang).
- **Versión del lenguaje:** Go 1.22.0.
- **Entorno de desarrollo:** Visual Studio Code.
- **Control de versiones:** Git y GitHub.
- **Tipo de aplicación:** Programa de consola.

## Funcionalidades

El sistema está dividido en cinco módulos principales:

### 1. Gestión de alumnos

- Registrar alumnos.
- Consultar los alumnos registrados.
- Validar los datos y el nivel de cada alumno.
- Actualizar y eliminar registros mediante las operaciones disponibles en el sistema.

### 2. Gestión de instructores

- Registrar instructores.
- Consultar los instructores registrados.
- Validar la información de cada instructor.
- Actualizar y eliminar registros mediante las operaciones disponibles en el sistema.

### 3. Gestión de clases

- Registrar clases con nombre, fecha y nivel requerido.
- Asignar un instructor a cada clase.
- Establecer el número máximo de alumnos.
- Validar que el instructor exista antes de registrar una clase.
- Controlar los datos de las clases registradas.

### 4. Gestión de reservas

- Registrar reservas de alumnos en clases.
- Comprobar que el alumno y la clase existan.
- Verificar que el nivel del alumno cumpla el requisito de la clase.
- Evitar reservas duplicadas activas para un mismo alumno y clase.
- Controlar que no se supere el cupo máximo.
- Cancelar reservas y liberar los cupos correspondientes.

### 5. Seguimiento deportivo

- Registrar evaluaciones de los alumnos.
- Evaluar equilibrio, remada y control de tabla.
- Asignar puntuaciones de 1 a 5.
- Guardar observaciones sobre el desempeño.
- Calcular el promedio de las puntuaciones.

El promedio sirve como referencia del desempeño y no modifica automáticamente el nivel del alumno.

## Estructura del proyecto

```text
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
├── main.go
├── go.mod
└── README.md
```

## Conceptos de programación orientada a objetos aplicados

Durante el desarrollo se aplicaron los siguientes conceptos:

- **Estructuras (struct):** representan las entidades principales del sistema, como alumnos, instructores, clases, reservas y evaluaciones.
- **Métodos:** permiten definir comportamientos y operaciones asociados a las estructuras.
- **Encapsulación:** se utiliza para controlar el acceso a los campos mediante identificadores no exportados y métodos de acceso.
- **Interfaces:** se implementa la interfaz `Validable`, que permite establecer un comportamiento común para validar diferentes entidades.
- **Manejo de errores:** se utilizan errores para controlar situaciones como registros duplicados, datos inválidos, identificadores inexistentes y reservas que no cumplen las condiciones establecidas.

## Organización interna

El paquete `sistema` centraliza la administración de los datos y la comunicación entre los diferentes módulos.

Para organizar la información se utilizan mapas (`map`), que permiten almacenar y consultar las entidades mediante sus identificadores.

También se utiliza ordenamiento para presentar los registros de manera organizada.

## Requisitos

Para ejecutar el proyecto se necesita:

- Tener instalado Go 1.22.0 o una versión compatible.
- Tener Git instalado si se desea clonar el repositorio.
- Contar con una terminal o un entorno de desarrollo como Visual Studio Code.

## Instalación y ejecución

### 1. Clonar el repositorio

```bash
git clone https://github.com/JerDDL360/sistema-gestion-escuela-surf.git
```

### 2. Entrar en la carpeta del proyecto

```bash
cd sistema-gestion-escuela-surf
```

### 3. Ejecutar el programa

```bash
go run .
```

## Ejecución de pruebas

Para ejecutar las pruebas automatizadas del paquete principal del sistema y comprobar el funcionamiento de los paquetes del proyecto, utiliza:

```bash
go test ./...
```

Para comprobar que todos los paquetes compilan correctamente:

```bash
go build ./...
```

## Almacenamiento de información

El sistema utiliza almacenamiento temporal en memoria mediante estructuras de datos tipo `map`.

Esto significa que los registros se mantienen mientras la aplicación está ejecutándose. Al cerrar el programa, la información se pierde y debe ingresarse nuevamente al iniciar una nueva ejecución.

El proyecto está diseñado como una aplicación de consola y no utiliza actualmente una base de datos.

## Autor

**Jeremy Daniel Delgado Lopez**

Estudiante de Ingeniería en Ciberseguridad

Universidad Internacional del Ecuador (UIDE)
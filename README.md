# Sistema de Gestión para una Escuela de Surf

Aplicación desarrollada en Go para administrar las actividades principales de una escuela de surf. Permite gestionar alumnos, instructores, clases, reservas y evaluaciones de seguimiento.

El proyecto utiliza una estructura modular y cuenta con una API REST que permite consultar información y registrar alumnos mediante solicitudes HTTP.

## Objetivo

Desarrollar un sistema que facilite la organización de una escuela de surf, aplicando conceptos de programación orientada a objetos, separación de responsabilidades, validaciones y manejo de datos.

## Tecnologías utilizadas

- Go 1.22 o superior.
- API REST mediante el paquete `net/http`.
- JSON para el intercambio de información.
- Git y GitHub para el control de versiones.
- Pruebas automatizadas con el paquete `testing` de Go.

## Funcionalidades principales

### Gestión de alumnos
- Registrar alumnos.
- Consultar alumnos registrados.
- Buscar alumnos por su identificador.
- Validar los datos ingresados.

### Gestión de instructores
- Registrar y consultar instructores.
- Administrar sus especialidades.

### Gestión de clases
- Crear y consultar clases.
- Asignar instructores.
- Definir niveles y capacidad de participantes.

### Gestión de reservas
- Registrar reservas para las clases.
- Validar la disponibilidad de cupos.
- Evitar reservas duplicadas.
- Cancelar reservas y liberar espacios.

### Seguimiento de alumnos
- Registrar evaluaciones de desempeño.
- Calificar equilibrio, remada y control de tabla.
- Calcular el promedio de las evaluaciones.
- Guardar observaciones sobre el desempeño.

## API REST

El proyecto incorpora un servidor HTTP que permite acceder a diferentes recursos mediante endpoints.

Dirección local:

`http://localhost:8080`

Rutas disponibles:

| Método | Endpoint | Descripción |
|---|---|---|
| GET | `/api/health` | Comprueba el estado del servidor. |
| GET | `/api/alumnos` | Consulta todos los alumnos. |
| POST | `/api/alumnos` | Registra un nuevo alumno. |
| GET | `/api/alumnos/{id}` | Busca un alumno por su ID. |
| GET | `/api/instructores` | Consulta los instructores. |
| GET | `/api/clases` | Consulta las clases. |
| GET | `/api/reservas` | Consulta las reservas. |
| GET | `/api/evaluaciones` | Consulta las evaluaciones. |
| GET | `/api/resumen` | Muestra un resumen general del sistema. |

La API utiliza respuestas JSON y códigos de estado HTTP para comunicar el resultado de las operaciones.

## Estructura del proyecto

```text
sistema-gestion-escuela-surf/
│
├── alumnos/
│   └── alumnos.go
│
├── api/
│   ├── servidor.go
│   └── servidor_test.go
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
├── datos_demo.go
├── main.go
├── go.mod
└── README.md
```

## Instalación y ejecución

Clonar el repositorio:

```bash
git clone https://github.com/JerDDL360/sistema-gestion-escuela-surf.git
```

Ingresar a la carpeta:

```bash
cd sistema-gestion-escuela-surf
```

Ejecutar la aplicación:

```bash
go run .
```

Al iniciar, se cargan datos de demostración y el servidor queda disponible en:

`http://localhost:8080`

La API puede probarse mediante herramientas como Postman, Insomnia o PowerShell.

## Pruebas y verificación

El proyecto incluye pruebas automatizadas para comprobar el funcionamiento de los módulos y de la API.

Ejecutar las pruebas:

```bash
go test ./...
```

Comprobar la compilación:

```bash
go build ./...
```

Realizar análisis estático:

```bash
go vet ./...
```

Las pruebas de la API incluyen consultas, registro de alumnos, validación de datos, prevención de registros duplicados y operaciones concurrentes.

## Almacenamiento de datos

Actualmente, el sistema utiliza almacenamiento en memoria. Esto significa que los datos se mantienen mientras la aplicación está ejecutándose, pero se restablecen al reiniciar el servidor.

El proyecto no utiliza una base de datos externa.

## Autor

Jeremy Daniel Delgado Lopez

Estudiante de Ingeniería en Ciberseguridad

Universidad Internacional del Ecuador (UIDE)

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/alumnos"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/clases"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/instructores"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/reservas"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/seguimiento"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/sistema"
)

// lector permite recibir datos ingresados por el usuario desde la consola.
var lector = bufio.NewReader(os.Stdin)

// leerTexto obtiene una línea de texto y elimina espacios innecesarios.
func leerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// leerEntero solicita un número entero y repite la petición
// cuando el usuario introduce un dato que no es válido.
func leerEntero(mensaje string) int {
	for {
		texto := leerTexto(mensaje)
		numero, err := strconv.Atoi(texto)

		if err == nil {
			return numero
		}

		fmt.Println("Ingrese un número válido.")
	}
}

// leerFecha convierte la fecha ingresada al formato utilizado por Go.
// Se utiliza el formato AAAA-MM-DD para evitar fechas incorrectas.
func leerFecha(mensaje string) time.Time {
	for {
		texto := leerTexto(mensaje)
		fecha, err := time.Parse("2006-01-02", texto)

		if err == nil {
			return fecha
		}

		fmt.Println("Fecha inválida. Utilice el formato AAAA-MM-DD.")
	}
}

// menuAlumnos permite registrar y consultar los alumnos de la escuela.
func menuAlumnos(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestión de alumnos ---")
		fmt.Println("1. Registrar alumno")
		fmt.Println("2. Listar alumnos")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opción: ")

		switch opcion {
		case 1:
			// Se solicitan los datos y se crea el alumno mediante su constructor.
			id := leerEntero("ID: ")
			nombre := leerTexto("Nombre: ")
			edad := leerEntero("Edad: ")
			telefono := leerTexto("Teléfono: ")
			nivel := leerTexto("Nivel (Principiante, Intermedio, Avanzado): ")

			alumno, err := alumnos.NewAlumno(id, nombre, edad, telefono, nivel)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// El sistema comprueba los datos antes de guardar el alumno.
			if err := s.RegistrarAlumno(alumno); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Alumno registrado correctamente.")
			}

		case 2:
			// Se obtiene la lista de alumnos registrados y se muestran sus datos.
			lista := s.ListarAlumnos()
			if len(lista) == 0 {
				fmt.Println("No hay alumnos registrados.")
				continue
			}

			for _, alumno := range lista {
				fmt.Printf("ID: %d | Nombre: %s | Edad: %d | Teléfono: %s | Nivel: %s\n",
					alumno.ID(), alumno.Nombre(), alumno.Edad(),
					alumno.Telefono(), alumno.Nivel())
			}

		case 0:
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}

// menuInstructores permite registrar y consultar los instructores.
func menuInstructores(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestión de instructores ---")
		fmt.Println("1. Registrar instructor")
		fmt.Println("2. Listar instructores")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opción: ")

		switch opcion {
		case 1:
			// Se recopilan los datos necesarios para crear un instructor.
			id := leerEntero("ID: ")
			nombre := leerTexto("Nombre: ")
			telefono := leerTexto("Teléfono: ")
			especialidad := leerTexto("Especialidad: ")

			instructor, err := instructores.NewInstructor(id, nombre, telefono, especialidad)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// Se registra el instructor si cumple las validaciones del sistema.
			if err := s.RegistrarInstructor(instructor); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Instructor registrado correctamente.")
			}

		case 2:
			// Se muestran todos los instructores almacenados.
			lista := s.ListarInstructores()
			if len(lista) == 0 {
				fmt.Println("No hay instructores registrados.")
				continue
			}

			for _, instructor := range lista {
				fmt.Printf("ID: %d | Nombre: %s | Teléfono: %s | Especialidad: %s\n",
					instructor.ID(), instructor.Nombre(),
					instructor.Telefono(), instructor.Especialidad())
			}

		case 0:
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}

// menuClases permite crear y consultar las clases disponibles.
func menuClases(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestión de clases ---")
		fmt.Println("1. Registrar clase")
		fmt.Println("2. Listar clases")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opción: ")

		switch opcion {
		case 1:
			// Se solicitan los datos de la clase, incluyendo fecha,
			// nivel requerido, instructor responsable y cupo máximo.
			id := leerEntero("ID: ")
			nombre := leerTexto("Nombre de la clase: ")
			fecha := leerFecha("Fecha (AAAA-MM-DD): ")
			nivel := leerTexto("Nivel requerido: ")
			instructorID := leerEntero("ID del instructor: ")
			cupo := leerEntero("Cupo máximo: ")

			clase, err := clases.NewClase(id, nombre, fecha, nivel, instructorID, cupo)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// El sistema valida los datos y comprueba que exista el instructor.
			if err := s.RegistrarClase(clase); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Clase registrada correctamente.")
			}

		case 2:
			// Se consultan las clases y se muestra su información principal.
			lista := s.ListarClases()
			if len(lista) == 0 {
				fmt.Println("No hay clases registradas.")
				continue
			}

			for _, clase := range lista {
				fmt.Printf("ID: %d | Nombre: %s | Fecha: %s | Nivel: %s | Instructor: %d | Cupos: %d\n",
					clase.ID(), clase.Nombre(), clase.Fecha().Format("2006-01-02"),
					clase.NivelRequerido(), clase.InstructorID(), clase.CupoMaximo())
			}

		case 0:
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}

// menuReservas gestiona la creación, consulta y cancelación de reservas.
func menuReservas(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestión de reservas ---")
		fmt.Println("1. Registrar reserva")
		fmt.Println("2. Listar reservas")
		fmt.Println("3. Cancelar reserva")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opción: ")

		switch opcion {
		case 1:
			// Se relaciona un alumno con una clase mediante una reserva.
			id := leerEntero("ID de la reserva: ")
			alumnoID := leerEntero("ID del alumno: ")
			claseID := leerEntero("ID de la clase: ")

			reserva, err := reservas.NewReserva(id, alumnoID, claseID, "Confirmada")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// El sistema comprueba el nivel del alumno, los cupos disponibles
			// y que no exista otra reserva activa para la misma clase.
			if err := s.RegistrarReserva(reserva); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Reserva registrada correctamente.")
			}

		case 2:
			// Se muestran las reservas junto con su estado actual.
			lista := s.ListarReservas()
			if len(lista) == 0 {
				fmt.Println("No hay reservas registradas.")
				continue
			}

			for _, reserva := range lista {
				fmt.Printf("ID: %d | Alumno: %d | Clase: %d | Estado: %s\n",
					reserva.ID(), reserva.AlumnoID(),
					reserva.ClaseID(), reserva.Estado())
			}

		case 3:
			// Al cancelar una reserva, el sistema cambia su estado.
			// Las reservas canceladas dejan de ocupar un cupo de la clase.
			id := leerEntero("ID de la reserva que desea cancelar: ")
			if err := s.CancelarReserva(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Reserva cancelada correctamente.")
			}

		case 0:
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}

// menuSeguimiento permite registrar y consultar las evaluaciones deportivas.
func menuSeguimiento(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Seguimiento deportivo ---")
		fmt.Println("1. Registrar evaluación")
		fmt.Println("2. Listar evaluaciones")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opción: ")

		switch opcion {
		case 1:
			// Se registran las puntuaciones del alumno en tres habilidades.
			// Cada puntuación debe encontrarse entre 1 y 5.
			id := leerEntero("ID de la evaluación: ")
			alumnoID := leerEntero("ID del alumno: ")
			claseID := leerEntero("ID de la clase: ")
			equilibrio := leerEntero("Equilibrio (1-5): ")
			remada := leerEntero("Remada (1-5): ")
			control := leerEntero("Control de tabla (1-5): ")
			observaciones := leerTexto("Observaciones: ")

			evaluacion, err := seguimiento.NewEvaluacion(
				id, alumnoID, claseID, equilibrio,
				remada, control, observaciones,
			)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// Se almacena la evaluación si los datos y las relaciones son válidos.
			if err := s.RegistrarEvaluacion(evaluacion); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Evaluación registrada correctamente.")
			}

		case 2:
			// Se muestran las evaluaciones y el promedio de las tres habilidades.
			// El promedio sirve como referencia y no modifica automáticamente
			// el nivel del alumno.
			lista := s.ListarEvaluaciones()
			if len(lista) == 0 {
				fmt.Println("No hay evaluaciones registradas.")
				continue
			}

			for _, evaluacion := range lista {
				fmt.Printf(
					"ID: %d | Alumno: %d | Clase: %d | Equilibrio: %d | Remada: %d | Control: %d | Promedio: %.2f | Observaciones: %s\n",
					evaluacion.ID(), evaluacion.AlumnoID(), evaluacion.ClaseID(),
					evaluacion.Equilibrio(), evaluacion.Remada(),
					evaluacion.ControlTabla(), evaluacion.CalcularPromedio(),
					evaluacion.Observaciones(),
				)
			}

		case 0:
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}

// main crea una instancia del sistema y mantiene activo el menú principal.
// Desde aquí se accede a los diferentes módulos de la escuela de surf.
func main() {
	escuela := sistema.NewSistema()

	for {
		fmt.Println("\nSistema de Gestión para una Escuela de Surf")
		fmt.Println("1. Gestión de alumnos")
		fmt.Println("2. Gestión de instructores")
		fmt.Println("3. Gestión de clases")
		fmt.Println("4. Gestión de reservas")
		fmt.Println("5. Seguimiento deportivo")
		fmt.Println("6. Salir")

		opcion := leerEntero("Seleccione una opción: ")

		// Cada opción dirige al usuario al módulo correspondiente.
		switch opcion {
		case 1:
			menuAlumnos(escuela)
		case 2:
			menuInstructores(escuela)
		case 3:
			menuClases(escuela)
		case 4:
			menuReservas(escuela)
		case 5:
			menuSeguimiento(escuela)
		case 6:
			fmt.Println("Saliendo del sistema...")
			return
		default:
			fmt.Println("Opción no válida. Intente nuevamente.")
		}
	}
}

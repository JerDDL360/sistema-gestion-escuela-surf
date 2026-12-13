package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/alumnos"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/api"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/clases"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/instructores"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/reservas"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/seguimiento"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/sistema"
)

// lector permite recibir datos ingresados por el usuario desde la consola.
var lector = bufio.NewReader(os.Stdin)

// leerTexto obtiene una linea de texto y elimina espacios innecesarios.
func leerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// leerEntero solicita un numero entero y repite la peticion
// cuando el usuario introduce un dato no valido.
func leerEntero(mensaje string) int {
	for {
		texto := leerTexto(mensaje)
		numero, err := strconv.Atoi(texto)

		if err == nil {
			return numero
		}

		fmt.Println("Ingrese un numero valido.")
	}
}

// leerFecha convierte la fecha ingresada al formato utilizado por Go.
func leerFecha(mensaje string) time.Time {
	for {
		texto := leerTexto(mensaje)
		fecha, err := time.Parse("2006-01-02", texto)

		if err == nil {
			return fecha
		}

		fmt.Println("Fecha invalida. Utilice el formato AAAA-MM-DD.")
	}
}

// menuAlumnos permite registrar y consultar los alumnos de la escuela.
func menuAlumnos(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestion de alumnos ---")
		fmt.Println("1. Registrar alumno")
		fmt.Println("2. Listar alumnos")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			id := leerEntero("ID: ")
			nombre := leerTexto("Nombre: ")
			edad := leerEntero("Edad: ")
			telefono := leerTexto("Telefono: ")
			nivel := leerTexto("Nivel (Principiante, Intermedio, Avanzado): ")

			alumno, err := alumnos.NewAlumno(id, nombre, edad, telefono, nivel)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if err := s.RegistrarAlumno(alumno); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Alumno registrado correctamente.")
			}

		case 2:
			lista := s.ListarAlumnos()
			if len(lista) == 0 {
				fmt.Println("No hay alumnos registrados.")
				continue
			}

			for _, alumno := range lista {
				fmt.Printf("ID: %d | Nombre: %s | Edad: %d | Telefono: %s | Nivel: %s\n",
					alumno.ID(), alumno.Nombre(), alumno.Edad(),
					alumno.Telefono(), alumno.Nivel())
			}

		case 0:
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// menuInstructores permite registrar y consultar los instructores.
func menuInstructores(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestion de instructores ---")
		fmt.Println("1. Registrar instructor")
		fmt.Println("2. Listar instructores")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			id := leerEntero("ID: ")
			nombre := leerTexto("Nombre: ")
			telefono := leerTexto("Telefono: ")
			especialidad := leerTexto("Especialidad: ")

			instructor, err := instructores.NewInstructor(id, nombre, telefono, especialidad)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if err := s.RegistrarInstructor(instructor); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Instructor registrado correctamente.")
			}

		case 2:
			lista := s.ListarInstructores()
			if len(lista) == 0 {
				fmt.Println("No hay instructores registrados.")
				continue
			}

			for _, instructor := range lista {
				fmt.Printf("ID: %d | Nombre: %s | Telefono: %s | Especialidad: %s\n",
					instructor.ID(), instructor.Nombre(),
					instructor.Telefono(), instructor.Especialidad())
			}

		case 0:
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// menuClases permite crear y consultar las clases disponibles.
func menuClases(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestion de clases ---")
		fmt.Println("1. Registrar clase")
		fmt.Println("2. Listar clases")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			id := leerEntero("ID: ")
			nombre := leerTexto("Nombre de la clase: ")
			fecha := leerFecha("Fecha (AAAA-MM-DD): ")
			nivel := leerTexto("Nivel requerido: ")
			instructorID := leerEntero("ID del instructor: ")
			cupo := leerEntero("Cupo maximo: ")

			clase, err := clases.NewClase(id, nombre, fecha, nivel, instructorID, cupo)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if err := s.RegistrarClase(clase); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Clase registrada correctamente.")
			}

		case 2:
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
			fmt.Println("Opcion no valida.")
		}
	}
}

// menuReservas gestiona la creacion, consulta y cancelacion de reservas.
func menuReservas(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Gestion de reservas ---")
		fmt.Println("1. Registrar reserva")
		fmt.Println("2. Listar reservas")
		fmt.Println("3. Cancelar reserva")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			id := leerEntero("ID de la reserva: ")
			alumnoID := leerEntero("ID del alumno: ")
			claseID := leerEntero("ID de la clase: ")

			reserva, err := reservas.NewReserva(id, alumnoID, claseID, "Confirmada")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if err := s.RegistrarReserva(reserva); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Reserva registrada correctamente.")
			}

		case 2:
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
			id := leerEntero("ID de la reserva que desea cancelar: ")
			if err := s.CancelarReserva(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Reserva cancelada correctamente.")
			}

		case 0:
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// menuSeguimiento permite registrar y consultar las evaluaciones deportivas.
func menuSeguimiento(s *sistema.Sistema) {
	for {
		fmt.Println("\n--- Seguimiento deportivo ---")
		fmt.Println("1. Registrar evaluacion")
		fmt.Println("2. Listar evaluaciones")
		fmt.Println("0. Volver")
		opcion := leerEntero("Seleccione una opcion: ")

		switch opcion {
		case 1:
			id := leerEntero("ID de la evaluacion: ")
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

			if err := s.RegistrarEvaluacion(evaluacion); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Evaluacion registrada correctamente.")
			}

		case 2:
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
			fmt.Println("Opcion no valida.")
		}
	}
}

// main carga los datos de demostracion e inicia el servidor web.
func main() {
	escuela := sistema.NewSistema()

	if err := cargarDatosDemo(escuela); err != nil {
		fmt.Println("Error al cargar los datos de demostracion:", err)
		return
	}

	fmt.Println("Datos de demostracion cargados correctamente.")

	servidor := api.NuevoServidor(escuela)

	fmt.Println("======================================")
	fmt.Println(" SISTEMA DE GESTION - ESCUELA DE SURF")
	fmt.Println("======================================")
	fmt.Println("Servidor iniciado en: http://localhost:8080")
	fmt.Println("API disponible en: http://localhost:8080/api")
	fmt.Println("Presiona Ctrl + C para detener el servidor.")

	if err := http.ListenAndServe(":8080", servidor.Handler()); err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}

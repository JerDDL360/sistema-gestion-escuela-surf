package main

import (
	"fmt"
	"time"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/alumnos"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/clases"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/instructores"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/reservas"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/seguimiento"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/sistema"
)

// cargarDatosDemo registra información inicial para las demostraciones.
func cargarDatosDemo(escuela *sistema.Sistema) error {

	// Registrar instructor.
	instructor, err := instructores.NewInstructor(
		1, "Carlos", "0991234567", "Surf para principiantes",
	)
	if err != nil {
		return err
	}
	if err := escuela.RegistrarInstructor(instructor); err != nil {
		return err
	}

	// Registrar alumnos.
	datosAlumnos := []struct {
		id       int
		nombre   string
		edad     int
		telefono string
		nivel    string
	}{
		{1, "Daniel", 22, "0987654321", "Principiante"},
		{2, "Andres", 21, "0987654322", "Principiante"},
		{3, "Mateo", 23, "0987654323", "Principiante"},
		{4, "Luis", 20, "0987654324", "Principiante"},
		{5, "Pedro", 24, "0987654325", "Principiante"},
		{6, "Sofia", 22, "0987654326", "Principiante"},
	}

	for _, datos := range datosAlumnos {
		alumno, err := alumnos.NewAlumno(
			datos.id, datos.nombre, datos.edad,
			datos.telefono, datos.nivel,
		)
		if err != nil {
			return fmt.Errorf("alumno %d: %w", datos.id, err)
		}
		if err := escuela.RegistrarAlumno(alumno); err != nil {
			return err
		}
	}

	// Registrar clases.
	claseInicial, err := clases.NewClase(
		1,
		"Surf inicial",
		time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local),
		"Principiante",
		1,
		5,
	)
	if err != nil {
		return err
	}
	if err := escuela.RegistrarClase(claseInicial); err != nil {
		return err
	}

	claseIntermedia, err := clases.NewClase(
		2,
		"Surf intermedio",
		time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local),
		"Intermedio",
		1,
		5,
	)
	if err != nil {
		return err
	}
	if err := escuela.RegistrarClase(claseIntermedia); err != nil {
		return err
	}

	// Registrar cinco reservas para llenar la clase inicial.
	for id := 1; id <= 5; id++ {
		reserva, err := reservas.NewReserva(id, id, 1, "Confirmada")
		if err != nil {
			return err
		}
		if err := escuela.RegistrarReserva(reserva); err != nil {
			return err
		}
	}

	// Cancelar la reserva de Daniel y crear una nueva.
	if err := escuela.CancelarReserva(1); err != nil {
		return err
	}

	nuevaReserva, err := reservas.NewReserva(6, 1, 1, "Confirmada")
	if err != nil {
		return err
	}
	if err := escuela.RegistrarReserva(nuevaReserva); err != nil {
		return err
	}

	// Registrar una evaluación de ejemplo.
	evaluacion, err := seguimiento.NewEvaluacion(
		1, 1, 1, 4, 3, 5,
		"Buen desempeño durante la clase.",
	)
	if err != nil {
		return err
	}
	if err := escuela.RegistrarEvaluacion(evaluacion); err != nil {
		return err
	}

	return nil
}

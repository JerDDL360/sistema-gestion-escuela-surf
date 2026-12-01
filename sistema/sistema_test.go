package sistema

import (
	"testing"
	"time"

	"github.com/JerDDL360/sistema-gestion-escuela-surf/alumnos"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/clases"
	"github.com/JerDDL360/sistema-gestion-escuela-surf/instructores"
)

// crearAlumnoPrueba genera un alumno válido para las pruebas.
func crearAlumnoPrueba(t *testing.T, id int, nombre string) *alumnos.Alumno {
	t.Helper()

	alumno, err := alumnos.NewAlumno(
		id,
		nombre,
		20,
		"0991234567",
		"Principiante",
	)

	if err != nil {
		t.Fatalf("no se pudo crear el alumno de prueba: %v", err)
	}

	return alumno
}

// crearInstructorPrueba genera un instructor válido para las pruebas.
func crearInstructorPrueba(t *testing.T, id int, nombre string) *instructores.Instructor {
	t.Helper()

	instructor, err := instructores.NewInstructor(
		id,
		nombre,
		"0991234567",
		"Surf",
	)

	if err != nil {
		t.Fatalf("no se pudo crear el instructor de prueba: %v", err)
	}

	return instructor
}

// TestRegistrarAlumno comprueba el registro de alumnos.
func TestRegistrarAlumno(t *testing.T) {
	t.Run("registro correcto", func(t *testing.T) {
		s := NewSistema()
		alumno := crearAlumnoPrueba(t, 1, "Carlos")

		err := s.RegistrarAlumno(alumno)

		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if _, err := s.BuscarAlumno(1); err != nil {
			t.Fatalf("el alumno debería estar registrado: %v", err)
		}
	})

	t.Run("ID duplicado", func(t *testing.T) {
		s := NewSistema()
		alumno1 := crearAlumnoPrueba(t, 1, "Carlos")
		alumno2 := crearAlumnoPrueba(t, 1, "Daniel")

		if err := s.RegistrarAlumno(alumno1); err != nil {
			t.Fatalf("error al registrar el primer alumno: %v", err)
		}

		err := s.RegistrarAlumno(alumno2)

		if err == nil {
			t.Fatal("se esperaba un error por ID duplicado")
		}
	})

	t.Run("alumno nulo", func(t *testing.T) {
		s := NewSistema()

		err := s.RegistrarAlumno(nil)

		if err == nil {
			t.Fatal("se esperaba un error al registrar un alumno nulo")
		}
	})
}

// TestBuscarAlumno comprueba la búsqueda por ID.
func TestBuscarAlumno(t *testing.T) {
	s := NewSistema()
	alumno := crearAlumnoPrueba(t, 1, "Carlos")

	if err := s.RegistrarAlumno(alumno); err != nil {
		t.Fatalf("error al registrar el alumno: %v", err)
	}

	t.Run("alumno existente", func(t *testing.T) {
		encontrado, err := s.BuscarAlumno(1)

		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if encontrado.Nombre() != "Carlos" {
			t.Errorf("se esperaba Carlos, se obtuvo %s", encontrado.Nombre())
		}
	})

	t.Run("alumno inexistente", func(t *testing.T) {
		_, err := s.BuscarAlumno(99)

		if err == nil {
			t.Fatal("se esperaba un error para un ID inexistente")
		}
	})
}

// TestListarAlumnos comprueba el listado y su orden.
func TestListarAlumnos(t *testing.T) {
	s := NewSistema()

	t.Run("lista vacía", func(t *testing.T) {
		lista := s.ListarAlumnos()

		if len(lista) != 0 {
			t.Fatalf("se esperaba una lista vacía, se obtuvieron %d alumnos", len(lista))
		}
	})

	t.Run("lista ordenada por ID", func(t *testing.T) {
		alumnosPrueba := []*alumnos.Alumno{
			crearAlumnoPrueba(t, 3, "Pedro"),
			crearAlumnoPrueba(t, 1, "Carlos"),
			crearAlumnoPrueba(t, 2, "Daniel"),
		}

		for _, alumno := range alumnosPrueba {
			if err := s.RegistrarAlumno(alumno); err != nil {
				t.Fatalf("error al registrar alumno: %v", err)
			}
		}

		lista := s.ListarAlumnos()

		if len(lista) != 3 {
			t.Fatalf("se esperaban 3 alumnos, se obtuvieron %d", len(lista))
		}

		for i, esperado := range []int{1, 2, 3} {
			if lista[i].ID() != esperado {
				t.Errorf("posición %d: se esperaba ID %d, se obtuvo %d", i, esperado, lista[i].ID())
			}
		}
	})
}

// TestActualizarAlumno comprueba la modificación de datos.
func TestActualizarAlumno(t *testing.T) {
	t.Run("actualización correcta", func(t *testing.T) {
		s := NewSistema()
		alumno := crearAlumnoPrueba(t, 1, "Carlos")

		if err := s.RegistrarAlumno(alumno); err != nil {
			t.Fatalf("error al registrar alumno: %v", err)
		}

		err := s.ActualizarAlumno(1, "Carlos Pérez", 22, "0987654321", "Intermedio")

		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		actualizado, err := s.BuscarAlumno(1)

		if err != nil {
			t.Fatalf("error al buscar alumno actualizado: %v", err)
		}

		if actualizado.Nombre() != "Carlos Pérez" {
			t.Errorf("nombre incorrecto: %s", actualizado.Nombre())
		}

		if actualizado.Edad() != 22 {
			t.Errorf("edad incorrecta: %d", actualizado.Edad())
		}

		if actualizado.Nivel() != "Intermedio" {
			t.Errorf("nivel incorrecto: %s", actualizado.Nivel())
		}
	})

	t.Run("actualización con datos inválidos", func(t *testing.T) {
		s := NewSistema()
		alumno := crearAlumnoPrueba(t, 1, "Carlos")

		if err := s.RegistrarAlumno(alumno); err != nil {
			t.Fatalf("error al registrar alumno: %v", err)
		}

		err := s.ActualizarAlumno(1, "", 22, "0987654321", "Intermedio")

		if err == nil {
			t.Fatal("se esperaba un error por nombre vacío")
		}

		original, err := s.BuscarAlumno(1)

		if err != nil {
			t.Fatalf("error al buscar el alumno: %v", err)
		}

		if original.Nombre() != "Carlos" {
			t.Error("los datos originales no deberían haberse modificado")
		}
	})

	t.Run("alumno inexistente", func(t *testing.T) {
		s := NewSistema()

		err := s.ActualizarAlumno(99, "Carlos", 22, "0987654321", "Intermedio")

		if err == nil {
			t.Fatal("se esperaba un error para un alumno inexistente")
		}
	})
}

// TestEliminarAlumno comprueba la eliminación de alumnos.
func TestEliminarAlumno(t *testing.T) {
	t.Run("eliminación correcta", func(t *testing.T) {
		s := NewSistema()
		alumno := crearAlumnoPrueba(t, 1, "Carlos")

		if err := s.RegistrarAlumno(alumno); err != nil {
			t.Fatalf("error al registrar alumno: %v", err)
		}

		if err := s.EliminarAlumno(1); err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		_, err := s.BuscarAlumno(1)

		if err == nil {
			t.Fatal("el alumno no debería seguir registrado")
		}
	})

	t.Run("alumno inexistente", func(t *testing.T) {
		s := NewSistema()

		err := s.EliminarAlumno(99)

		if err == nil {
			t.Fatal("se esperaba un error para un alumno inexistente")
		}
	})
}

// TestRegistrarInstructor comprueba el registro de instructores.
func TestRegistrarInstructor(t *testing.T) {
	t.Run("registro correcto", func(t *testing.T) {
		s := NewSistema()
		instructor := crearInstructorPrueba(t, 1, "Andrés")

		if err := s.RegistrarInstructor(instructor); err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if _, err := s.BuscarInstructor(1); err != nil {
			t.Fatalf("el instructor debería estar registrado: %v", err)
		}
	})

	t.Run("ID duplicado", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar el primer instructor: %v", err)
		}

		err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Pedro"))

		if err == nil {
			t.Fatal("se esperaba un error por ID duplicado")
		}
	})

	t.Run("instructor nulo", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(nil); err == nil {
			t.Fatal("se esperaba un error al registrar un instructor nulo")
		}
	})
}

// TestBuscarInstructor comprueba la búsqueda por ID.
func TestBuscarInstructor(t *testing.T) {
	s := NewSistema()

	if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
		t.Fatalf("error al registrar instructor: %v", err)
	}

	t.Run("instructor existente", func(t *testing.T) {
		encontrado, err := s.BuscarInstructor(1)

		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if encontrado.Nombre() != "Andrés" {
			t.Errorf("se esperaba Andrés, se obtuvo %s", encontrado.Nombre())
		}
	})

	t.Run("instructor inexistente", func(t *testing.T) {
		if _, err := s.BuscarInstructor(99); err == nil {
			t.Fatal("se esperaba un error para un ID inexistente")
		}
	})
}

// TestListarInstructores comprueba el listado y su orden.
func TestListarInstructores(t *testing.T) {
	s := NewSistema()

	t.Run("lista vacía", func(t *testing.T) {
		if len(s.ListarInstructores()) != 0 {
			t.Fatal("se esperaba una lista vacía")
		}
	})

	t.Run("lista ordenada por ID", func(t *testing.T) {
		for _, instructor := range []*instructores.Instructor{
			crearInstructorPrueba(t, 3, "Pedro"),
			crearInstructorPrueba(t, 1, "Andrés"),
			crearInstructorPrueba(t, 2, "Carlos"),
		} {
			if err := s.RegistrarInstructor(instructor); err != nil {
				t.Fatalf("error al registrar instructor: %v", err)
			}
		}

		lista := s.ListarInstructores()

		if len(lista) != 3 {
			t.Fatalf("se esperaban 3 instructores, se obtuvieron %d", len(lista))
		}

		for i, esperado := range []int{1, 2, 3} {
			if lista[i].ID() != esperado {
				t.Errorf("posición %d: se esperaba ID %d, se obtuvo %d", i, esperado, lista[i].ID())
			}
		}
	})
}

// TestActualizarInstructor comprueba la modificación de datos.
func TestActualizarInstructor(t *testing.T) {
	t.Run("actualización correcta", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		err := s.ActualizarInstructor(1, "Andrés Pérez", "0987654321", "Instructor avanzado")

		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		actualizado, err := s.BuscarInstructor(1)
		if err != nil {
			t.Fatalf("error al buscar instructor actualizado: %v", err)
		}

		if actualizado.Nombre() != "Andrés Pérez" {
			t.Errorf("nombre incorrecto: %s", actualizado.Nombre())
		}

		if actualizado.Telefono() != "0987654321" {
			t.Errorf("teléfono incorrecto: %s", actualizado.Telefono())
		}

		if actualizado.Especialidad() != "Instructor avanzado" {
			t.Errorf("especialidad incorrecta: %s", actualizado.Especialidad())
		}
	})

	t.Run("actualización con datos inválidos", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		err := s.ActualizarInstructor(1, "", "0987654321", "Surf")

		if err == nil {
			t.Fatal("se esperaba un error por nombre vacío")
		}

		original, err := s.BuscarInstructor(1)
		if err != nil {
			t.Fatalf("error al buscar instructor: %v", err)
		}

		if original.Nombre() != "Andrés" {
			t.Error("los datos originales no deberían haberse modificado")
		}
	})

	t.Run("instructor inexistente", func(t *testing.T) {
		s := NewSistema()

		if err := s.ActualizarInstructor(99, "Andrés", "0987654321", "Surf"); err == nil {
			t.Fatal("se esperaba un error para un instructor inexistente")
		}
	})
}

// TestEliminarInstructor comprueba la eliminación de instructores.
func TestEliminarInstructor(t *testing.T) {
	t.Run("eliminación correcta", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		if err := s.EliminarInstructor(1); err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if _, err := s.BuscarInstructor(1); err == nil {
			t.Fatal("el instructor no debería seguir registrado")
		}
	})

	t.Run("instructor inexistente", func(t *testing.T) {
		s := NewSistema()

		if err := s.EliminarInstructor(99); err == nil {
			t.Fatal("se esperaba un error para un instructor inexistente")
		}
	})

	t.Run("instructor con clases asociadas", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		fecha := time.Date(2026, time.November, 26, 10, 0, 0, 0, time.UTC)

		clase, err := clases.NewClase(1, "Surf inicial", fecha, "Principiante", 1, 5)
		if err != nil {
			t.Fatalf("no se pudo crear la clase de prueba: %v", err)
		}

		s.clases[clase.ID()] = clase

		err = s.EliminarInstructor(1)

		if err == nil {
			t.Fatal("no se debería eliminar un instructor que tiene clases asociadas")
		}
	})
}

// crearClasePrueba genera una clase válida para las pruebas.
func crearClasePrueba(t *testing.T, id int, instructorID int, nombre string) *clases.Clase {
	t.Helper()

	fecha := time.Date(2026, time.November, 26, 10, 0, 0, 0, time.UTC)

	clase, err := clases.NewClase(
		id,
		nombre,
		fecha,
		"Principiante",
		instructorID,
		5,
	)
	if err != nil {
		t.Fatalf("no se pudo crear la clase de prueba: %v", err)
	}

	return clase
}

// TestRegistrarClase comprueba el registro de clases.
func TestRegistrarClase(t *testing.T) {
	t.Run("registro correcto", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		clase := crearClasePrueba(t, 1, 1, "Surf inicial")

		if err := s.RegistrarClase(clase); err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if _, err := s.BuscarClase(1); err != nil {
			t.Fatalf("la clase debería estar registrada: %v", err)
		}
	})

	t.Run("ID duplicado", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		if err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf inicial")); err != nil {
			t.Fatalf("error al registrar la primera clase: %v", err)
		}

		err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf intermedio"))
		if err == nil {
			t.Fatal("se esperaba un error por ID duplicado")
		}
	})

	t.Run("clase nula", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarClase(nil); err == nil {
			t.Fatal("se esperaba un error al registrar una clase nula")
		}
	})

	t.Run("instructor inexistente", func(t *testing.T) {
		s := NewSistema()
		clase := crearClasePrueba(t, 1, 99, "Surf inicial")

		if err := s.RegistrarClase(clase); err == nil {
			t.Fatal("se esperaba un error porque el instructor no está registrado")
		}
	})
}

// TestBuscarClase comprueba la búsqueda de clases por ID.
func TestBuscarClase(t *testing.T) {
	s := NewSistema()

	if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
		t.Fatalf("error al registrar instructor: %v", err)
	}

	if err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf inicial")); err != nil {
		t.Fatalf("error al registrar clase: %v", err)
	}

	t.Run("clase existente", func(t *testing.T) {
		encontrada, err := s.BuscarClase(1)
		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		if encontrada.Nombre() != "Surf inicial" {
			t.Errorf("se esperaba Surf inicial, se obtuvo %s", encontrada.Nombre())
		}
	})

	t.Run("clase inexistente", func(t *testing.T) {
		if _, err := s.BuscarClase(99); err == nil {
			t.Fatal("se esperaba un error para una clase inexistente")
		}
	})
}

// TestListarClases comprueba el listado y su orden.
func TestListarClases(t *testing.T) {
	s := NewSistema()

	t.Run("lista vacía", func(t *testing.T) {
		if len(s.ListarClases()) != 0 {
			t.Fatal("se esperaba una lista vacía")
		}
	})

	t.Run("lista ordenada por ID", func(t *testing.T) {
		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		for _, clase := range []*clases.Clase{
			crearClasePrueba(t, 3, 1, "Surf avanzado"),
			crearClasePrueba(t, 1, 1, "Surf inicial"),
			crearClasePrueba(t, 2, 1, "Surf intermedio"),
		} {
			if err := s.RegistrarClase(clase); err != nil {
				t.Fatalf("error al registrar clase: %v", err)
			}
		}

		lista := s.ListarClases()
		if len(lista) != 3 {
			t.Fatalf("se esperaban 3 clases, se obtuvieron %d", len(lista))
		}

		for i, esperado := range []int{1, 2, 3} {
			if lista[i].ID() != esperado {
				t.Errorf("posición %d: se esperaba ID %d, se obtuvo %d", i, esperado, lista[i].ID())
			}
		}
	})
}

// TestActualizarClase comprueba la modificación de datos de una clase.
func TestActualizarClase(t *testing.T) {
	t.Run("actualización correcta", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 2, "Pedro")); err != nil {
			t.Fatalf("error al registrar segundo instructor: %v", err)
		}

		if err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf inicial")); err != nil {
			t.Fatalf("error al registrar clase: %v", err)
		}

		nuevaFecha := time.Date(2026, time.November, 27, 11, 0, 0, 0, time.UTC)
		err := s.ActualizarClase(1, "Surf intermedio", nuevaFecha, "Intermedio", 2, 8)
		if err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}

		actualizada, err := s.BuscarClase(1)
		if err != nil {
			t.Fatalf("error al buscar clase actualizada: %v", err)
		}

		if actualizada.Nombre() != "Surf intermedio" {
			t.Errorf("nombre incorrecto: %s", actualizada.Nombre())
		}
		if actualizada.NivelRequerido() != "Intermedio" {
			t.Errorf("nivel requerido incorrecto: %s", actualizada.NivelRequerido())
		}
		if actualizada.InstructorID() != 2 {
			t.Errorf("se esperaba instructor ID 2, se obtuvo %d", actualizada.InstructorID())
		}
		if actualizada.CupoMaximo() != 8 {
			t.Errorf("se esperaba cupo máximo 8, se obtuvo %d", actualizada.CupoMaximo())
		}
		if !actualizada.Fecha().Equal(nuevaFecha) {
			t.Errorf("fecha incorrecta: %v", actualizada.Fecha())
		}
	})

	t.Run("datos inválidos conservan la clase original", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}
		if err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf inicial")); err != nil {
			t.Fatalf("error al registrar clase: %v", err)
		}

		fecha := time.Date(2026, time.November, 27, 11, 0, 0, 0, time.UTC)
		err := s.ActualizarClase(1, "", fecha, "Intermedio", 1, 8)
		if err == nil {
			t.Fatal("se esperaba un error por nombre vacío")
		}

		original, err := s.BuscarClase(1)
		if err != nil {
			t.Fatalf("error al buscar clase: %v", err)
		}
		if original.Nombre() != "Surf inicial" {
			t.Error("los datos originales no deberían haberse modificado")
		}
	})

	t.Run("instructor inexistente", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}
		if err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf inicial")); err != nil {
			t.Fatalf("error al registrar clase: %v", err)
		}

		fecha := time.Date(2026, time.November, 27, 11, 0, 0, 0, time.UTC)
		if err := s.ActualizarClase(1, "Surf intermedio", fecha, "Intermedio", 99, 8); err == nil {
			t.Fatal("se esperaba un error porque el instructor no está registrado")
		}
	})

	t.Run("clase inexistente", func(t *testing.T) {
		s := NewSistema()
		fecha := time.Date(2026, time.November, 27, 11, 0, 0, 0, time.UTC)

		if err := s.ActualizarClase(99, "Surf intermedio", fecha, "Intermedio", 1, 8); err == nil {
			t.Fatal("se esperaba un error para una clase inexistente")
		}
	})
}

// TestEliminarClase comprueba la eliminación de clases.
func TestEliminarClase(t *testing.T) {
	t.Run("eliminación correcta", func(t *testing.T) {
		s := NewSistema()

		if err := s.RegistrarInstructor(crearInstructorPrueba(t, 1, "Andrés")); err != nil {
			t.Fatalf("error al registrar instructor: %v", err)
		}
		if err := s.RegistrarClase(crearClasePrueba(t, 1, 1, "Surf inicial")); err != nil {
			t.Fatalf("error al registrar clase: %v", err)
		}

		if err := s.EliminarClase(1); err != nil {
			t.Fatalf("no se esperaba un error: %v", err)
		}
		if _, err := s.BuscarClase(1); err == nil {
			t.Fatal("la clase no debería seguir registrada")
		}
	})

	t.Run("clase inexistente", func(t *testing.T) {
		s := NewSistema()

		if err := s.EliminarClase(99); err == nil {
			t.Fatal("se esperaba un error para una clase inexistente")
		}
	})
}

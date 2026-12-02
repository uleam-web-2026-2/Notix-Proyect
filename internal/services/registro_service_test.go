package services

import (
	"errors"
	"testing"
	"time"

	"notix/internal/models"
	"notix/internal/repository"
)

// repoRegistroFalso guarda lo que le pidieron crear y puede fingir correo
// duplicado. Implementa RegistroRepository.
type repoRegistroFalso struct {
	correoDuplicado bool
	creadas         []models.DatosRegistro
	llegadas        []time.Time
	roles           []string
}

func (r *repoRegistroFalso) ExisteCorreo(correo string) (bool, error) {
	return r.correoDuplicado, nil
}

func (r *repoRegistroFalso) CrearCuentaYEmbudo(datos models.DatosRegistro, claveHash, rol string, llegada time.Time) (models.Usuario, error) {
	r.creadas = append(r.creadas, datos)
	r.llegadas = append(r.llegadas, llegada)
	r.roles = append(r.roles, rol)
	return models.Usuario{ID: 9, Nombre: datos.Nombre, Correo: datos.Correo}, nil
}

func registroValido() RegistroInput {
	return RegistroInput{
		Nombre: "Persona Nueva",
		Correo: "Nueva@Notix.test",
		Clave:  "clave-segura-2026",
	}
}

// El ref solo pasa limpio: minúsculas, a-z, 0-9, _ y -, hasta 40 letras.
// Cualquier otra cosa queda vacía.
func TestLimpiarOrigen(t *testing.T) {
	casos := []struct {
		entra, sale string
	}{
		{"tiktok", "tiktok"},
		{"TikTok", "tiktok"},
		{"instagram-2026", "instagram-2026"},
		{"facebook_pagina", "facebook_pagina"},
		{"tik tok", ""},
		{"tiktok!!", ""},
		{"", ""},
		{"linkedin.com/notix", ""},
	}
	for _, c := range casos {
		if sale := LimpiarOrigen(c.entra); sale != c.sale {
			t.Fatalf("LimpiarOrigen(%q) = %q, se esperaba %q", c.entra, sale, c.sale)
		}
	}
}

// El ref que llega por Registro también queda limpio antes de guardarse.
func TestRegistroLimpiaElRefAntesDeGuardar(t *testing.T) {
	repo := &repoRegistroFalso{}
	s := NewRegistroService(repo)
	if _, err := s.Registrar(RegistroInput{Nombre: "Persona", Correo: "p@notix.test", Clave: "clave-segura", Origen: "TikTok 2026!"}); err != nil {
		t.Fatal(err)
	}
	if repo.creadas[0].Origen != "" {
		t.Fatalf("un ref inválido tenía que quedar vacío, quedó %q", repo.creadas[0].Origen)
	}
	if _, err := s.Registrar(RegistroInput{Nombre: "Persona", Correo: "p2@notix.test", Clave: "clave-segura", Origen: "tiktok"}); err != nil {
		t.Fatal(err)
	}
	if repo.creadas[1].Origen != "tiktok" {
		t.Fatalf("un ref válido tenía que guardarse tal cual, quedó %q", repo.creadas[1].Origen)
	}
}

// llegada_en inválida (futura o de más de 30 días) no se usa: el servicio
// pone el momento del registro. Nunca copia registrado_en hacia llegada_en:
// la llegada válida se respeta tal cual.
func TestRegistroValidaLaLlegada(t *testing.T) {
	ahora := time.Now().UTC()
	casos := []struct {
		nombre   string
		llegada  *time.Time
		invalida bool
	}{
		{"futura", ptrTiempo(ahora.Add(2 * time.Hour)), true},
		{"de hace 40 días", ptrTiempo(ahora.AddDate(0, 0, -40)), true},
		{"de hace 10 días", ptrTiempo(ahora.AddDate(0, 0, -10)), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			repo := &repoRegistroFalso{}
			s := NewRegistroService(repo)
			in := registroValido()
			in.Llegada = c.llegada
			if _, err := s.Registrar(in); err != nil {
				t.Fatal(err)
			}
			guardada := repo.llegadas[0]
			if c.invalida {
				// el momento del registro: reciente, y NO la llegada recibida
				if guardada.Before(ahora) {
					t.Fatalf("llegada inválida tenía que caer en el momento del registro, llegó %v", guardada)
				}
				if mismoMomento(guardada, *c.llegada) {
					t.Fatalf("llegada inválida no tenía que guardarse tal cual: %v", guardada)
				}
			} else {
				if !mismoMomento(guardada, *c.llegada) {
					t.Fatalf("llegada válida se guardó como %v, se esperaba %v", guardada, c.llegada)
				}
			}
		})
	}
}

// Sin llegada_en: se usa el momento del registro.
func TestRegistroSinLlegadaUsaElMomentoDelRegistro(t *testing.T) {
	repo := &repoRegistroFalso{}
	s := NewRegistroService(repo)
	antes := time.Now().UTC()
	if _, err := s.Registrar(registroValido()); err != nil {
		t.Fatal(err)
	}
	guardada := repo.llegadas[0]
	if guardada.Before(antes) || guardada.After(time.Now().UTC()) {
		t.Fatalf("sin llegada_en se esperaba el momento del registro, llegó %v", guardada)
	}
}

// El correo duplicado responde con el error que el handler traduce a 409.
func TestRegistroCorreoDuplicado(t *testing.T) {
	s := NewRegistroService(&repoRegistroFalso{correoDuplicado: true})
	_, err := s.Registrar(registroValido())
	if !errors.Is(err, ErrCorreoDuplicado) || !errors.Is(err, repository.ErrCorreoDuplicado) {
		t.Fatalf("se esperaba ErrCorreoDuplicado, llegó %v", err)
	}
}

// Contacto: opcional, false por defecto; y el usuario nuevo nace
// propietario, que solo le da control sobre SUS tableros.
func TestRegistroContactoOpcionalYRolPropietario(t *testing.T) {
	repo := &repoRegistroFalso{}
	s := NewRegistroService(repo)
	if _, err := s.Registrar(registroValido()); err != nil {
		t.Fatal(err)
	}
	if repo.creadas[0].AceptaContacto {
		t.Fatal("sin marca la casilla, acepta_contacto es false")
	}
	if repo.roles[0] != models.RolPropietario {
		t.Fatalf("el registro nace propietario, no %q", repo.roles[0])
	}

	in := registroValido()
	in.Correo = "otra@notix.test"
	in.AceptaContacto = true
	if _, err := s.Registrar(in); err != nil {
		t.Fatal(err)
	}
	if !repo.creadas[1].AceptaContacto {
		t.Fatal("la casilla marcada se respeta")
	}
}

// Datos que no sirven: 422 antes de tocar el repositorio.
func TestRegistroRechazaDatosInvalidos(t *testing.T) {
	casos := []struct {
		nombre string
		in     RegistroInput
	}{
		{"nombre vacío", RegistroInput{Correo: "a@notix.test", Clave: "clave-segura"}},
		{"correo sin formato", RegistroInput{Nombre: "Persona", Correo: "no-es-correo", Clave: "clave-segura"}},
		{"clave corta", RegistroInput{Nombre: "Persona", Correo: "a@notix.test", Clave: "corta"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			repo := &repoRegistroFalso{}
			s := NewRegistroService(repo)
			_, err := s.Registrar(c.in)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("se esperaba ErrInvalidInput, llegó %v", err)
			}
			if len(repo.creadas) != 0 {
				t.Fatal("con datos inválidos no se crea nada")
			}
		})
	}
}

func ptrTiempo(t time.Time) *time.Time { return &t }

func mismoMomento(a, b time.Time) bool {
	d := a.Sub(b)
	if d < 0 {
		d = -d
	}
	return d < time.Second
}

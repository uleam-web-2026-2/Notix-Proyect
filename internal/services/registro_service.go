package services

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"notix/internal/models"
	"notix/internal/repository"
)

var ErrCorreoDuplicado = repository.ErrCorreoDuplicado

// límites del registro, en un solo lugar.
const (
	nombreMax      = 150
	correoMax      = 254
	claveMin       = 8
	claveMax       = 100
	origenMax      = 40
	llegadaMaxDias = 30
)

// origenValido: a-z, 0-9, guion y guion bajo. Si ref no cumple, queda vacío.
var origenValido = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

// correoValido: forma mínima local@dominio.tld, sin espacios.
var correoValido = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// RegistroInput es lo validado que el servicio necesita para crear la cuenta.
// El handler se encarga de decodificar y de parsear llegada_en; aquí llega
// como apuntador ya limpio (nil = no vino).
type RegistroInput struct {
	Nombre         string
	Correo         string
	Clave          string
	Origen         string // ref, ya limpio por LimpiarOrigen
	Llegada        *time.Time
	AceptaContacto bool
}

// RegistroRepository es lo que el servicio necesita para crear cuentas.
type RegistroRepository interface {
	// ExisteCorreo dice si ya hay una cuenta con ese correo.
	ExisteCorreo(correo string) (bool, error)
	// CrearCuentaYEmbudo crea usuario, cuenta y fila del embudo en la misma
	// transacción. rol es el rol de la cuenta; llegada es la fecha de
	// llegada ya validada (nunca una copia del momento del registro).
	CrearCuentaYEmbudo(datos models.DatosRegistro, claveHash string, rol string, llegada time.Time) (models.Usuario, error)
}

// RegistroService crea cuentas nuevas. No emite token: el token sigue
// saliendo solo de /login, con su limitación de tasa. El usuario nuevo
// recibe el rol propietario: es dueño de los tableros que cree. Eso no le
// da acceso a tableros ajenos (el permiso por tablero lo resuelve
// AccessRepository.RoleForBoard: creador o invitación activa).
type RegistroService struct {
	repo RegistroRepository
}

func NewRegistroService(repo RegistroRepository) *RegistroService {
	return &RegistroService{repo: repo}
}

// ResultadoRegistro es lo que se responde: el usuario, sin clave ni hash.
type ResultadoRegistro struct {
	Usuario        models.Usuario
	Rol            string
	Origen         string
	AceptaContacto bool
}

func (s *RegistroService) Registrar(input RegistroInput) (ResultadoRegistro, error) {
	input.Nombre = strings.TrimSpace(input.Nombre)
	input.Correo = strings.ToLower(strings.TrimSpace(input.Correo))
	if input.Nombre == "" || utf8.RuneCountInString(input.Nombre) > nombreMax {
		return ResultadoRegistro{}, fmt.Errorf("%w: el nombre es obligatorio y de hasta %d letras", ErrInvalidInput, nombreMax)
	}
	if input.Correo == "" || len(input.Correo) > correoMax || !correoValido.MatchString(input.Correo) {
		return ResultadoRegistro{}, fmt.Errorf("%w: el correo no es válido", ErrInvalidInput)
	}
	if len(input.Clave) < claveMin || len(input.Clave) > claveMax {
		return ResultadoRegistro{}, fmt.Errorf("%w: la clave debe tener entre %d y %d letras", ErrInvalidInput, claveMin, claveMax)
	}
	input.Origen = LimpiarOrigen(input.Origen)
	if len(input.Origen) > origenMax {
		input.Origen = ""
	}

	// La llegada es la fecha real en la que el cliente vio ?ref= por primera
	// vez. Se valida: no futura y no más de 30 días. Si falta o no sirve,
	// se usa el momento del registro. Nunca se copia registrado_en.
	llegada := time.Now().UTC()
	if input.Llegada != nil {
		if !input.Llegada.After(time.Now().Add(time.Second)) && input.Llegada.After(llegada.AddDate(0, 0, -llegadaMaxDias)) {
			llegada = input.Llegada.UTC()
		}
	}

	duplicado, err := s.repo.ExisteCorreo(input.Correo)
	if err != nil {
		return ResultadoRegistro{}, err
	}
	if duplicado {
		return ResultadoRegistro{}, ErrCorreoDuplicado
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Clave), bcrypt.DefaultCost)
	if err != nil {
		return ResultadoRegistro{}, fmt.Errorf("cifrar la clave del registro: %w", err)
	}

	usuario, err := s.repo.CrearCuentaYEmbudo(models.DatosRegistro{
		Nombre:         input.Nombre,
		Correo:         input.Correo,
		Origen:         input.Origen,
		AceptaContacto: input.AceptaContacto,
	}, string(hash), models.RolPropietario, llegada)
	if err != nil {
		return ResultadoRegistro{}, err
	}
	return ResultadoRegistro{
		Usuario:        usuario,
		Rol:            models.RolPropietario,
		Origen:         input.Origen,
		AceptaContacto: input.AceptaContacto,
	}, nil
}

// LimpiarOrigen deja pasar solo a-z, 0-9, _ y -, hasta 40 letras. Cualquier
// otra cosa (mayúsculas, espacios, símbolos, texto vacío) queda como cadena
// vacía: no se guarda basura del ref.
func LimpiarOrigen(ref string) string {
	ref = strings.TrimSpace(strings.ToLower(ref))
	if !origenValido.MatchString(ref) {
		return ""
	}
	return ref
}

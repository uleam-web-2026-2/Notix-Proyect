package repository

import (
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"notix/internal/models"
)

// ErrCorreoDuplicado: ya existe una cuenta con ese correo (409).
var ErrCorreoDuplicado = errors.New("el correo ya tiene una cuenta")

// RegistroRepository crea, en una sola transacción, el usuario, su cuenta y
// la fila del embudo. Si algo falla, no queda ninguna de las tres.
type RegistroRepository struct {
	db *gorm.DB
}

func NewRegistroRepository(db *gorm.DB) *RegistroRepository {
	return &RegistroRepository{db: db}
}

// ExisteCorreo revisa si ya hay una cuenta con ese correo, para responder
// 409 antes de intentar crear nada.
func (r *RegistroRepository) ExisteCorreo(correo string) (bool, error) {
	var cuenta models.Cuenta
	res := r.db.Where("correo = ?", correo).Limit(1).Find(&cuenta)
	if res.Error != nil {
		return false, fmt.Errorf("buscar correo en cuentas: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}

// CrearCuentaYEmbudo crea usuario, cuenta y evento del embudo en la misma
// transacción. El hash de la clave ya viene calculado.
func (r *RegistroRepository) CrearCuentaYEmbudo(datos models.DatosRegistro, claveHash string, rol string, llegada time.Time) (models.Usuario, error) {
	var usuario models.Usuario
	err := r.db.Transaction(func(tx *gorm.DB) error {
		usuario = models.Usuario{
			Nombre: datos.Nombre,
			Correo: datos.Correo,
			Clave:  claveHash,
		}
		if err := tx.Create(&usuario).Error; err != nil {
			return traducirDuplicado(err)
		}
		cuenta := models.Cuenta{
			UsuarioID:      usuario.ID,
			Correo:         datos.Correo,
			ClaveHash:      claveHash,
			Rol:            rol,
			Origen:         datos.Origen,
			AceptaContacto: datos.AceptaContacto,
		}
		if err := tx.Create(&cuenta).Error; err != nil {
			return traducirDuplicado(err)
		}
		// registrado_en se calcula ANTES que llegada_en y llegada nunca puede
		// quedar por delante del registro: si el reloj retrocede entre el
		// servicio y aquí (NTP), el CHECK (llegada_en <= registrado_en) de la
		// migración 0002 rompería el INSERT. Por eso se recorta llegada al
		// registrado, solo en ese caso borde.
		registrado := time.Now().UTC()
		if llegada.IsZero() || llegada.After(registrado) {
			llegada = registrado
		}
		evento := models.EventoEmbudo{
			UsuarioID:    usuario.ID,
			Origen:       datos.Origen,
			LlegadaEn:    llegada,
			RegistradoEn: registrado,
		}
		if err := tx.Create(&evento).Error; err != nil {
			return traducirDuplicado(err)
		}
		return nil
	})
	if err != nil {
		return models.Usuario{}, err
	}
	return usuario, nil
}

// traducirDuplicado convierte la violación de unicidad de PostgreSQL en el
// error de negocio ErrCorreoDuplicado (409), para el caso de dos registros
// concurrentes con el mismo correo.
func traducirDuplicado(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w", ErrCorreoDuplicado)
	}
	return err
}

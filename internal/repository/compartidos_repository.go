package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"notix/internal/models"
)

// CompartidoRepository guarda las invitaciones de tableros.
type CompartidoRepository struct {
	db *gorm.DB
}

func NewCompartidoRepository(db *gorm.DB) *CompartidoRepository {
	return &CompartidoRepository{db: db}
}

// PorTablero lista los compartidos activos, con el usuario invitado.
func (r *CompartidoRepository) PorTablero(tableroID uint) ([]models.TableroCompartido, error) {
	var lista []models.TableroCompartido
	err := r.db.
		Where("tablero_id = ? AND estado_invitacion = ?", tableroID, models.InvitacionActiva).
		Preload("Usuario").
		Order("agregado ASC, id ASC").
		Find(&lista).Error
	if err != nil {
		return nil, fmt.Errorf("listar compartidos del tablero %d: %w", tableroID, err)
	}
	if lista == nil {
		lista = []models.TableroCompartido{}
	}
	return lista, nil
}

// ErrCuentaSinRegistro: el correo no tiene cuenta. Lo define el paquete
// repository (el servicio lo traduce a ErrCuentaInexistente, suyo).
var ErrCuentaSinRegistro = errors.New("la persona debe registrarse en Notix antes de poder ser invitada")

// BuscarCuentaPorCorreo resuelve el id del usuario con esa cuenta. Sin
// cuenta: ErrCuentaSinRegistro (el servicio lo traduce a 422 con el mismo
// mensaje para todos).
func (r *CompartidoRepository) BuscarCuentaPorCorreo(correo string) (uint, error) {
	var cuenta models.Cuenta
	err := r.db.Where("correo = ?", correo).Limit(1).Find(&cuenta).Error
	if err != nil {
		return 0, fmt.Errorf("buscar cuenta por correo: %w", err)
	}
	if cuenta.ID == 0 {
		return 0, ErrCuentaSinRegistro
	}
	return cuenta.UsuarioID, nil
}

func (r *CompartidoRepository) YaInvitado(tableroID, usuarioID uint) (bool, error) {
	var ya bool
	err := r.db.Model(&models.TableroCompartido{}).Select("count(*) > 0").
		Where("tablero_id = ? AND usuario_id = ?", tableroID, usuarioID).Scan(&ya).Error
	if err != nil {
		return false, fmt.Errorf("revisar invitación en tablero %d: %w", tableroID, err)
	}
	return ya, nil
}

// Invitar crea la invitación activa con rol colaborador (no hay ruta de
// aceptación).
func (r *CompartidoRepository) Invitar(tableroID, usuarioID uint) (models.TableroCompartido, error) {
	compartido := models.TableroCompartido{
		TableroID:        tableroID,
		UsuarioID:        usuarioID,
		RolEnTablero:     models.RolColaborador,
		EstadoInvitacion: models.InvitacionActiva,
	}
	if err := r.db.Create(&compartido).Error; err != nil {
		return models.TableroCompartido{}, fmt.Errorf("crear invitación: %w", err)
	}
	if err := r.db.Preload("Usuario").First(&compartido, compartido.ID).Error; err != nil {
		return models.TableroCompartido{}, fmt.Errorf("recargar invitación: %w", err)
	}
	return compartido, nil
}

func (r *CompartidoRepository) Buscar(id uint) (models.TableroCompartido, error) {
	var c models.TableroCompartido
	err := r.db.First(&c, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.TableroCompartido{}, ErrNotFound
	}
	if err != nil {
		return models.TableroCompartido{}, fmt.Errorf("buscar compartido %d: %w", id, err)
	}
	return c, nil
}

func (r *CompartidoRepository) Revocar(id uint) error {
	if err := r.db.Delete(&models.TableroCompartido{}, id).Error; err != nil {
		return fmt.Errorf("revocar compartido %d: %w", id, err)
	}
	return nil
}

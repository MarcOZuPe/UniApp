package acceso

import "errors"

var (
	ErrEmailEnUso                    = errors.New("el correo ya está registrado")
	ErrAdministradorInicialRequerido = errors.New("no existe administrador y faltan ADMIN_EMAIL/ADMIN_INITIAL_PASSWORD")
	ErrCredenciales                  = errors.New("correo o contraseña incorrectos")
	ErrNoEncontrado                  = errors.New("no encontrado")
	ErrTokenInvalido                 = errors.New("enlace inválido o vencido")
	ErrRolNoPermitido                = errors.New("rol no permitido para registro público")
	ErrDemasiadosIntentos            = errors.New("demasiados intentos; espera 15 minutos")
	ErrNoAutorizado                  = errors.New("no autorizado")
	ErrCoordinadorNoEncontrado       = errors.New("coordinador no encontrado")
	ErrClaveActualIncorrecta         = errors.New("la contraseña actual no es correcta")
	ErrDemasiadosCambiosClave        = errors.New("se ha excedido el número máximo de cambios de contraseña; intenta más tarde")
)

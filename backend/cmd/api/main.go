package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	ctrl "uniapp/internal/adapters/http/acceso"
	ctrlCatalogo "uniapp/internal/adapters/http/catalogo"
	ctrlIncidente "uniapp/internal/adapters/http/incidente"
	ctrlOferta "uniapp/internal/adapters/http/oferta"
	ctrlPanel "uniapp/internal/adapters/http/panel"
	ctrlReserva "uniapp/internal/adapters/http/reserva"
	ctrlSesion "uniapp/internal/adapters/http/sesion"
	ctrlTutor "uniapp/internal/adapters/http/tutor"
	accesoRepo "uniapp/internal/adapters/repositories/postgres/acceso"
	catalogoRepo "uniapp/internal/adapters/repositories/postgres/catalogo"
	incidenteRepo "uniapp/internal/adapters/repositories/postgres/incidente"
	ofertaRepo "uniapp/internal/adapters/repositories/postgres/oferta"
	panelRepo "uniapp/internal/adapters/repositories/postgres/panel"
	reservaRepo "uniapp/internal/adapters/repositories/postgres/reserva"
	sesionRepo "uniapp/internal/adapters/repositories/postgres/sesion"
	tutorRepo "uniapp/internal/adapters/repositories/postgres/tutor"
	modelo "uniapp/internal/application/acceso"
	modeloCatalogo "uniapp/internal/application/catalogo"
	modeloIncidente "uniapp/internal/application/incidente"
	modeloPanel "uniapp/internal/application/panel"
	modeloReserva "uniapp/internal/application/reserva"
	modeloTutor "uniapp/internal/application/tutor"
	infra "uniapp/internal/infrastructure"
	"uniapp/internal/infrastructure/config"
	"uniapp/internal/infrastructure/lockout"
	storage "uniapp/internal/infrastructure/storage"
	"uniapp/internal/infrastructure/swaggerui"
	"uniapp/migrations"
)

const (
	limiteDeEnvio     = 10 * time.Second
	intentosDeEnvio   = 3
	esperaEntreEnvios = 2 * time.Second
	intervaloLimpieza = time.Minute
)

func main() {
	registro := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)

	configuracion, err := config.Cargar()
	if err != nil {
		registro.Fatal(err)
	}
	registro.Printf("frontend de enlaces: %s (APP_ENV=%s; orígenes permitidos: %v)", configuracion.OrigenFrontend, configuracion.Entorno, configuracion.OrigenesFrontend)

	ctx, detener := context.WithCancel(context.Background())
	defer detener()

	baseDatos := prepararBaseDatos(ctx, registro, configuracion)
	iniciarOutbox(ctx, baseDatos, configuracion, registro)

	servicio := construirServicio(ctx, registro, configuracion, baseDatos)
	if err := asegurarAdministradorInicial(ctx, registro, servicio, configuracion); err != nil {
		registro.Fatalf("administrador inicial: %v", err)
	}
	go limpiarRegistrosVencidosPeriodicamente(ctx, registro, servicio)

	if configuracion.SembrarSintetico {
		repositorioSesion := sesionRepo.RepositorioPostgres{DB: baseDatos}

		if err := sesionRepo.SembrarSintetico(
			ctx,
			sesionRepo.DependenciasSiembraSesion{
				BaseDatos:    baseDatos,
				Repositorio:  repositorioSesion,
				DominioTutor: primerDominio(configuracion.DominiosTutor),
			},
		); err != nil {
			registro.Fatalf("semilla I05: %v", err)
		}

		registro.Println("sesion sintetica I05 lista")
	}

	controlador := ctrl.Nuevo(servicio, configuracion.CookieSegura)
	retencion := nuevoManejadorRetencion(ctx, baseDatos, configuracion, controlador.Autenticar(), registro)

	servicioTutor := modeloTutor.NuevoServicio(
		tutorRepo.RepositorioPostgres{DB: baseDatos},
		storage.AlmacenDocumentosFS{Directorio: configuracion.DirectorioDocumentos},
	)
	if configuracion.SembrarSintetico {
		if err := sembrarExpedientesTutores(ctx, baseDatos, configuracion, servicioTutor); err != nil {
			registro.Fatalf("semilla de expedientes de tutores: %v", err)
		}
		registro.Println("expedientes sintéticos I02 listos")
	}

	tutores := ctrlTutor.Nuevo(servicioTutor, controlador.Autenticar()).Rutas()

	catalogoServicio := modeloCatalogo.NuevoServicio(catalogoRepo.RepositorioPostgres{DB: baseDatos})
	if configuracion.SembrarSintetico {
		if err := sembrarCatalogoSintetico(ctx, baseDatos, catalogoServicio); err != nil {
			registro.Fatalf("semilla de catálogo: %v", err)
		}
		registro.Println("muestra sintética del catálogo I07 lista")
	}
	catalogo := ctrlCatalogo.Nuevo(catalogoServicio, controlador.Autenticar()).Rutas()

	servicioIncidente := modeloIncidente.NuevoServicio(
		incidenteRepo.RepositorioPostgres{DB: baseDatos},
		storage.AlmacenEvidenciasFS{Directorio: configuracion.DirectorioIncidentes},
	)
	if configuracion.SembrarSintetico {
		if err := incidenteRepo.SembrarTutoriasSinteticas(
			ctx,
			baseDatos,
			primerDominio(configuracion.DominiosTutor),
		); err != nil {
			registro.Fatalf("semilla de tutorías I13: %v", err)
		}
		registro.Println("tutorías sintéticas I13 listas")
	}
	incidentes := ctrlIncidente.Nuevo(servicioIncidente, controlador.Autenticar()).Rutas()

	servicioPanel := modeloPanel.NuevoServicio(
		panelRepo.RepositorioPostgres{DB: baseDatos},
	)
	paneles := ctrlPanel.Nuevo(servicioPanel, controlador.Autenticar()).Rutas()

	// Reservas I09: mantiene la autorización del flujo A.
	// I10 agrega la anticipación de recordatorios.
	reservas := construirServicioReserva(baseDatos, configuracion, servicio.Autorizacion)

	// Sesiones I05: conserva el catálogo y las rutas existentes.
	manejadorSesion := construirManejadorConSesion(dependenciasManejador{
		controlador:   controlador,
		tutores:       tutores,
		catalogo:      catalogo,
		reservas:      reservas,
		retencion:     retencion,
		registro:      registro,
		configuracion: configuracion,
		baseDatos:     baseDatos,
	})

	// Agenda y notificaciones I10.
	manejador := construirManejadorConAgenda(
		manejadorSesion,
		controlador.Autenticar(),
		registro,
		configuracion,
		baseDatos,
	)
	manejador = construirManejadorConIncidentes(manejador, incidentes, registro, configuracion)
	manejador = construirManejadorConPanel(manejador, paneles, registro, configuracion)
	manejador = construirManejadorConMinutos(manejador, controlador.Autenticar(), registro, configuracion, baseDatos)
	// Reporte de minutos I18.
	manejador = construirManejadorConReporte(manejador, controlador.Autenticar(), registro, configuracion, baseDatos)

	servidor := nuevoServidor(configuracion.Puerto, manejador)

	servidorSwagger := construirServidorSwagger(registro, configuracion, manejador)
	servirHastaSenalDeParada(registro, servidor, servidorSwagger, ctx)
}

func prepararBaseDatos(ctx context.Context, registro *log.Logger, configuracion config.Config) *sql.DB {
	baseDatos, err := migrations.Abrir(configuracion.DatabaseURL)
	if err != nil {
		registro.Fatalf("base de datos: %v", err)
	}
	if err := migrations.Migrar(ctx, baseDatos, migrations.FS); err != nil {
		registro.Fatalf("migraciones: %v", err)
	}
	if _, err := anticipacionRecordatorio(); err != nil {
		registro.Fatal(err)
	}
	return baseDatos
}

func construirServidorSwagger(registro *log.Logger, configuracion config.Config, manejador http.Handler) *http.Server {
	manejadorSwagger, err := swaggerui.Rutas(rutaContratoOpenAPI())
	if err != nil {
		registro.Printf("swagger: %v", err)
		return nil
	}
	muxSwagger := http.NewServeMux()
	// La API se expone también en este puerto para que "Try it out"
	// de Swagger UI use el mismo origen y no dependa de CORS.
	muxSwagger.Handle("/", manejador)
	rutasSwagger := ctrl.Encadenar(
		manejadorSwagger,
		ctrl.Recuperar(registro),
		ctrl.Registro(registro),
		ctrl.CabecerasSeguras(),
		ctrl.OrigenPermitido(configuracion.OrigenesFrontend...),
	)
	muxSwagger.Handle("/swagger", rutasSwagger)
	muxSwagger.Handle("/swagger/", rutasSwagger)
	return nuevoServidor(configuracion.PuertoSwagger, muxSwagger)
}

func construirServicio(
	ctx context.Context,
	registro *log.Logger,
	configuracion config.Config,
	baseDatos *sql.DB,
) *modelo.Servicio {
	mailer := construirMailer(configuracion)
	bus := construirBus(registro, mailer, configuracion)
	hasher := infra.NuevoHasher()
	fabrica := modelo.NuevaFabrica(hasher, configuracion.DominiosTutor)

	servicio := modelo.NuevoServicio(modelo.Dependencias{
		Repositorio:  accesoRepo.RepositorioPostgres{DB: baseDatos},
		Fabrica:      fabrica,
		Hasher:       hasher,
		Bus:          bus,
		TokensSesion: modelo.NuevoFirmadorSesion(configuracion.ClaveSesion),
		Lockout:      lockout.NuevaMemoria(),
		LockoutIP:    lockout.NuevaMemoriaPorIP(),
	})

	if liberados, err := servicio.Confirmacion.LimpiarRegistrosVencidos(ctx); err != nil {
		registro.Printf("limpieza de registros sin confirmar: %v", err)
	} else if liberados > 0 {
		registro.Printf("registros sin confirmar vencidos liberados: %d", liberados)
	}

	if configuracion.SembrarSintetico {
		if err := modelo.Sembrar(
			ctx,
			servicio,
			modelo.DatosSiembra{
				DominioTutor: configuracion.DominiosTutor,
				Clave:        configuracion.ClaveSemilla,
			},
		); err != nil {
			registro.Fatalf("semilla: %v", err)
		}

		for _, emailEscolar := range []string{
			modelo.EmailEscolarSintetico,
			modelo.EmailEscolarSinteticoDos,
		} {
			if err := modelo.SembrarVinculacion(
				ctx,
				servicio,
				modelo.DatosSiembraVinculacion{
					EmailApoderado: modelo.EmailApoderadoSintetico,
					EmailEscolar:   emailEscolar,
				},
			); err != nil {
				registro.Fatalf("semilla de vinculación: %v", err)
			}
		}

		registro.Println("cuentas sintéticas de prueba listas")
	}

	return servicio
}

// Servicio de reservas I09 con autorización del flujo A y outbox I10.
func construirServicioReserva(
	baseDatos *sql.DB,
	configuracion config.Config,
	autorizacion modeloReserva.PuertoAutorizacion,
) *modeloReserva.Servicio {
	anticipacion, _ := anticipacionRecordatorio() // Validada al arrancar.

	var analizador modeloReserva.Analizador = modeloReserva.AnalizadorBasico{}
	if strings.EqualFold(configuracion.AnalisisAdjuntos, "ninguno") {
		// El adjunto queda en cuarentena si no hay análisis disponible.
		analizador = modeloReserva.AnalizadorNoDisponible{}
	}

	return modeloReserva.NuevoServicio(modeloReserva.Dependencias{
		Repositorio: reservaRepo.RepositorioPostgres{
			DB:                       baseDatos,
			AnticipacionRecordatorio: anticipacion,
		},
		Oferta: ofertaConTutorReal(baseDatos, configuracion),
		Almacen: storage.AlmacenAdjuntosFS{
			Directorio: configuracion.DirectorioAdjuntos,
		},
		Analizador:   analizador,
		Limites:      modeloReserva.LimitesPorDefecto,
		Autorizacion: autorizacion,
	})
}

func sembrarExpedientesTutores(
	ctx context.Context,
	baseDatos *sql.DB,
	configuracion config.Config,
	servicio *modeloTutor.Servicio,
) error {
	repositorio := accesoRepo.RepositorioPostgres{DB: baseDatos}
	for _, email := range modelo.CorreosTutoresSinteticos(primerDominio(configuracion.DominiosTutor)) {
		tutor, err := repositorio.UsuarioPorEmail(ctx, email)
		if err != nil {
			return fmt.Errorf("buscar tutor sintético %s: %w", email, err)
		}
		if err := modeloTutor.SembrarExpedienteSintetico(ctx, servicio, tutor.ID); err != nil {
			return fmt.Errorf("sembrar expediente de %s: %w", email, err)
		}
	}
	return nil
}

func sembrarCatalogoSintetico(ctx context.Context, baseDatos *sql.DB, servicio *modeloCatalogo.Servicio) error {
	coordinador, err := (accesoRepo.RepositorioPostgres{DB: baseDatos}).UsuarioPorEmail(
		ctx, modelo.EmailCoordinadorSintetico,
	)
	if err != nil {
		return fmt.Errorf("buscar coordinador sintético: %w", err)
	}
	return modeloCatalogo.SembrarAprobacionSintetica(ctx, servicio, coordinador.ID)
}

// ofertaConTutorReal asocia la oferta de demostración al tutor sembrado para que la
// reserva conserve su UUID y aparezca en su agenda (I10). El horario sigue siendo
// sintético: la oferta real por curso y semana llega con I08.
func ofertaConTutorReal(baseDatos *sql.DB, configuracion config.Config) modeloReserva.PuertoOferta {
	base := time.Now().UTC()
	if !configuracion.SembrarSintetico {
		return modeloReserva.NuevaOfertaSintetica(base)
	}
	email := "tutor.prueba@" + primerDominio(configuracion.DominiosTutor)
	tutor, err := (accesoRepo.RepositorioPostgres{DB: baseDatos}).UsuarioPorEmail(context.Background(), email)
	if err != nil || tutor.ID == "" {
		return modeloReserva.NuevaOfertaSintetica(base)
	}
	return modeloReserva.NuevaOfertaSinteticaParaTutor(base, tutor.ID, tutor.NombreUso)
}

func construirMailer(configuracion config.Config) modelo.Mailer {
	var mailer modelo.Mailer = infra.LogMailer{
		MostrarCuerpo: !configuracion.CookieSegura,
	}

	if configuracion.SMTP.Host != "" {
		mailer = infra.SMTPMailer{
			Host:      configuracion.SMTP.Host,
			Puerto:    configuracion.SMTP.Puerto,
			Usuario:   configuracion.SMTP.Usuario,
			Clave:     configuracion.SMTP.Clave,
			Remitente: configuracion.SMTP.Remitente,
		}
	}

	return infra.NuevoReintentoMailer(
		infra.NuevoTiempoLimiteMailer(mailer, limiteDeEnvio),
		intentosDeEnvio,
		esperaEntreEnvios,
	)
}

func construirBus(
	registro *log.Logger,
	mailer modelo.Mailer,
	configuracion config.Config,
) *infra.Bus {
	bus := infra.NuevoBus()
	auditoria := infra.NuevaAuditoria(registro)

	for _, nombre := range []string{
		modelo.UsuarioRegistrado,
		modelo.IngresoExitoso,
		modelo.IngresoFallido,
		modelo.ClaveRestablecida,
		modelo.ClaveCambiada,
		modelo.RecuperacionSolicitada,
		modelo.ConfirmacionSolicitada,
		modelo.CorreoConfirmado,
		modelo.VinculacionSolicitada,
		modelo.VinculacionAceptada,
	} {
		bus.Registrar(nombre, auditoria)
	}

	bus.Registrar(
		modelo.RecuperacionSolicitada,
		infra.NuevoCorreoRecuperacion(mailer, configuracion.OrigenFrontend),
	)

	bus.Registrar(
		modelo.ConfirmacionSolicitada,
		infra.NuevoCorreoConfirmacion(mailer, configuracion.OrigenFrontend),
	)

	bus.Registrar(
		modelo.VinculacionSolicitada,
		infra.NuevoCorreoVinculacion(mailer, configuracion.OrigenFrontend),
	)
	bus.Registrar(
		modelo.ClaveCambiada,
		infra.NuevoCorreoCambioClave(mailer),
	)

	return bus
}

type dependenciasManejador struct {
	controlador   *ctrl.Controlador
	tutores       http.Handler
	catalogo      http.Handler
	reservas      *modeloReserva.Servicio
	retencion     http.Handler
	registro      *log.Logger
	configuracion config.Config
	baseDatos     *sql.DB
}

// Manejador principal: acceso, tutor, catálogo, oferta y reservas.
func construirManejador(deps dependenciasManejador) http.Handler {
	raiz := http.NewServeMux()

	raiz.Handle("/api/administracion/retencion/", deps.retencion)
	raiz.Handle("/api/tutor/", deps.tutores)
	raiz.Handle("/api/catalogo", deps.catalogo)
	raiz.Handle("/api/catalogo/", deps.catalogo)
	raiz.Handle(
		"/api/oferta/",
		ctrlOferta.Rutas(ofertaRepo.RepositorioPostgres{DB: deps.baseDatos}, deps.controlador.Autenticar()),
	)

	manejadorReserva := ctrlReserva.Nuevo(
		deps.reservas,
		deps.controlador.Autenticar(),
	).Rutas()

	raiz.Handle("/api/reserva", manejadorReserva)
	raiz.Handle("/api/reserva/", manejadorReserva)

	raiz.Handle("/", deps.controlador.Rutas())

	return ctrl.Encadenar(
		raiz,
		ctrl.Recuperar(deps.registro),
		ctrl.Registro(deps.registro),
		ctrl.CabecerasSeguras(),
		ctrl.OrigenPermitido(deps.configuracion.OrigenesFrontend...),
	)
}

// Extensión I05: sesiones y asistencias sin sustituir el flujo D.
func construirManejadorConSesion(deps dependenciasManejador) http.Handler {
	repositorioSesion := sesionRepo.RepositorioPostgres{
		DB: deps.baseDatos,
	}

	rutasSesion := ctrlSesion.Rutas(
		repositorioSesion,
		deps.controlador.Autenticar(),
		deps.configuracion.OrigenFrontend,
	)

	raiz := http.NewServeMux()

	raiz.Handle(
		"/api/sesion/",
		ctrl.Encadenar(
			rutasSesion,
			ctrl.Recuperar(deps.registro),
			ctrl.Registro(deps.registro),
			ctrl.CabecerasSeguras(),
			ctrl.OrigenPermitido(deps.configuracion.OrigenesFrontend...),
		),
	)

	raiz.Handle("/", construirManejador(deps))

	return raiz
}

// Extensión I10: agenda y notificaciones.
func construirManejadorConAgenda(
	anterior http.Handler,
	autenticar func(http.Handler) http.Handler,
	registro *log.Logger,
	configuracion config.Config,
	baseDatos *sql.DB,
) http.Handler {
	raiz := http.NewServeMux()

	rutasAgenda := ctrlReserva.RutasAgenda(
		reservaRepo.RepositorioPostgres{DB: baseDatos},
		autenticar,
	)

	raiz.Handle(
		"/api/agenda",
		ctrl.Encadenar(
			rutasAgenda,
			ctrl.Recuperar(registro),
			ctrl.Registro(registro),
			ctrl.CabecerasSeguras(),
			ctrl.OrigenPermitido(configuracion.OrigenesFrontend...),
		),
	)

	raiz.Handle(
		"/api/notificaciones",
		ctrl.Encadenar(
			ctrlSesion.RutasNotificaciones(
				sesionRepo.RepositorioOutboxPostgres{DB: baseDatos},
				autenticar,
			),
			ctrl.Recuperar(registro),
			ctrl.Registro(registro),
			ctrl.CabecerasSeguras(),
			ctrl.OrigenPermitido(configuracion.OrigenesFrontend...),
		),
	)

	raiz.Handle("/", anterior)
	return raiz
}

func construirManejadorConIncidentes(
	anterior, incidentes http.Handler,
	registro *log.Logger,
	configuracion config.Config,
) http.Handler {
	raiz := http.NewServeMux()
	rutas := ctrl.Encadenar(
		incidentes,
		ctrl.Recuperar(registro),
		ctrl.Registro(registro),
		ctrl.CabecerasSeguras(),
		ctrl.OrigenPermitido(configuracion.OrigenesFrontend...),
	)
	raiz.Handle("/api/incidentes", rutas)
	raiz.Handle("/api/incidentes/", rutas)
	raiz.Handle("/", anterior)
	return raiz
}

func construirManejadorConPanel(
	anterior, paneles http.Handler,
	registro *log.Logger,
	configuracion config.Config,
) http.Handler {
	raiz := http.NewServeMux()
	rutas := ctrl.Encadenar(
		paneles,
		ctrl.Recuperar(registro),
		ctrl.Registro(registro),
		ctrl.CabecerasSeguras(),
		ctrl.OrigenPermitido(configuracion.OrigenesFrontend...),
	)
	raiz.Handle("/api/coordinacion/metricas", rutas)
	raiz.Handle("/api/coordinacion/auditoria", rutas)
	raiz.Handle("/", anterior)
	return raiz
}

func nuevoServidor(puerto string, manejador http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":" + puerto,
		Handler:           manejador,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
}

func limpiarRegistrosVencidosPeriodicamente(
	ctx context.Context,
	registro *log.Logger,
	servicio *modelo.Servicio,
) {
	ticker := time.NewTicker(intervaloLimpieza)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if liberados, err := servicio.Confirmacion.LimpiarRegistrosVencidos(ctx); err != nil {
				registro.Printf("limpieza de registros sin confirmar: %v", err)
			} else if liberados > 0 {
				registro.Printf("registros sin confirmar vencidos liberados: %d", liberados)
			}
		case <-ctx.Done():
			return
		}
	}
}

func rutaContratoOpenAPI() string {
	if valor := strings.TrimSpace(os.Getenv("OPENAPI_PATH")); valor != "" {
		return valor
	}
	directorio, err := os.Getwd()
	if err != nil {
		return "docs/openapi.yaml"
	}
	for i := 0; i < 10; i++ {
		candidato := filepath.Join(directorio, "docs", "openapi.yaml")
		if info, err := os.Stat(candidato); err == nil && !info.IsDir() {
			return candidato
		}
		padre := filepath.Dir(directorio)
		if padre == directorio {
			break
		}
		directorio = padre
	}
	return "docs/openapi.yaml"
}

func servirHastaSenalDeParada(
	registro *log.Logger,
	servidor *http.Server,
	servidorSwagger *http.Server,
	ctx context.Context,
) {
	go func() {
		registro.Printf("API escuchando en %s", servidor.Addr)
		if err := servidor.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			registro.Fatal(err)
		}
	}()

	if servidorSwagger != nil {
		go func() {
			registro.Printf("Swagger UI escuchando en %s", servidorSwagger.Addr)
			if err := servidorSwagger.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				registro.Fatal(err)
			}
		}()
	}

	senalDeParada := make(chan os.Signal, 1)
	signal.Notify(senalDeParada, os.Interrupt, syscall.SIGTERM)
	<-senalDeParada

	contextoDeCierre, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	_ = servidor.Shutdown(contextoDeCierre)
	if servidorSwagger != nil {
		_ = servidorSwagger.Shutdown(contextoDeCierre)
	}
}

// Primer dominio no vacío de la lista.
func primerDominio(texto string) string {
	for _, parte := range strings.Split(texto, ",") {
		if dominio := strings.TrimSpace(parte); dominio != "" {
			return dominio
		}
	}
	return ""
}

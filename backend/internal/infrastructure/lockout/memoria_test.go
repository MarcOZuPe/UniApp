package lockout

import (
	"context"
	"fmt"
	"testing"
	"time"
)

var inicioLockout = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// F-08: los fallos antiguos de una cuenta que nunca se bloqueó deben dejar de contar.
func TestF08FallosAntiguosNoSeAcumulanIndefinidamente(t *testing.T) {
	actual := inicioLockout
	memoria := NuevaMemoriaConReloj(func() time.Time { return actual })
	ctx := context.Background()
	email := "ana@uni.edu.pe"
	for intento := 0; intento < maxFallos-1; intento++ {
		_ = memoria.RegistrarFallo(ctx, email)
	}
	actual = inicioLockout.Add(24 * time.Hour)
	_ = memoria.RegistrarFallo(ctx, email)
	if bloqueado, _ := memoria.EstaBloqueado(ctx, email); bloqueado {
		t.Fatal("F-08: un único fallo reciente no debe bloquear contando fallos caducados")
	}
}

func TestMemoriaPorIPBloqueaTrasMaximoDeFallos(t *testing.T) {
	actual := inicioLockout
	memoria := NuevaMemoriaPorIPConReloj(func() time.Time { return actual })
	ctx := context.Background()
	ip := "203.0.113.10"
	for intento := 0; intento < maxFallosPorIP; intento++ {
		_ = memoria.RegistrarFallo(ctx, ip)
	}
	if bloqueada, _ := memoria.EstaBloqueado(ctx, ip); !bloqueada {
		t.Fatal("la IP debe bloquearse al alcanzar el máximo de fallos")
	}
	actual = actual.Add(ventanaBloqueoPorIP + time.Second)
	if bloqueada, _ := memoria.EstaBloqueado(ctx, ip); bloqueada {
		t.Fatal("la IP no debe seguir bloqueada al vencer la ventana")
	}
	_ = memoria.RegistrarFallo(ctx, ip)
	if bloqueada, _ := memoria.EstaBloqueado(ctx, ip); bloqueada {
		t.Fatal("un fallo nuevo tras vencer la ventana no debe bloquear de inmediato")
	}
}

func TestMemoriaConstructoresYLimpieza(t *testing.T) {
	ctx := context.Background()
	memoria := NuevaMemoria()
	if err := memoria.RegistrarFallo(ctx, "limpiar@example.test"); err != nil {
		t.Fatal(err)
	}
	if err := memoria.LimpiarFallos(ctx, "limpiar@example.test"); err != nil {
		t.Fatal(err)
	}
	if bloqueada, _ := memoria.EstaBloqueado(ctx, "limpiar@example.test"); bloqueada {
		t.Fatal("LimpiarFallos debe eliminar el bloqueo")
	}

	porIP := NuevaMemoriaPorIP()
	if porIP == nil || porIP.maxFallos != maxFallosPorIP || porIP.ventanaBloqueo != ventanaBloqueoPorIP {
		t.Fatalf("configuración por IP inesperada: %+v", porIP)
	}
	porDefecto := nuevaMemoria(nil, 0, 0)
	if porDefecto.ahora == nil || porDefecto.maxFallos != maxFallosPorIP || porDefecto.ventanaBloqueo != ventanaBloqueo {
		t.Fatalf("valores por defecto inesperados: %+v", porDefecto)
	}
	if !porDefecto.conteoVencidoCon(nil, inicioLockout) {
		t.Fatal("un registro nulo debe considerarse vencido")
	}
}

func TestMemoriaLimpiaEntradasVencidas(t *testing.T) {
	actual := inicioLockout
	memoria := NuevaMemoriaConReloj(func() time.Time { return actual })
	ctx := context.Background()
	_ = memoria.RegistrarFallo(ctx, "vieja@example.test")

	actual = actual.Add(ventanaBloqueo + intervaloLimpieza + time.Second)
	_ = memoria.RegistrarFallo(ctx, "nueva@example.test")

	memoria.mu.Lock()
	_, existeVieja := memoria.fallos["vieja@example.test"]
	_, existeNueva := memoria.fallos["nueva@example.test"]
	total := len(memoria.fallos)
	memoria.mu.Unlock()
	if existeVieja || !existeNueva || total != 1 {
		t.Fatalf("se esperaba solo la entrada nueva; vieja=%v nueva=%v total=%d", existeVieja, existeNueva, total)
	}
}

func TestMemoriaAcotaCantidadDeEntradas(t *testing.T) {
	memoria := NuevaMemoriaConReloj(func() time.Time { return inicioLockout })
	memoria.maxEntradas = 3
	ctx := context.Background()
	for i := 0; i < 6; i++ {
		_ = memoria.RegistrarFallo(ctx, fmt.Sprintf("usuario%d@example.test", i))
	}
	memoria.mu.Lock()
	total := len(memoria.fallos)
	memoria.mu.Unlock()
	if total > memoria.maxEntradas {
		t.Fatalf("el mapa de fallos debe quedar acotado a %d entradas, quedó en %d", memoria.maxEntradas, total)
	}
}

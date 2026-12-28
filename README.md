# resilient-otel-go

Primer puerto Go de [resilient-otel 0.4.0](https://github.com/valianx/resilient-otel/tree/390bfc2). Proveedores locales de OpenTelemetry para trazas, métricas y logs. Requiere Go 1.27.1 o compatible. El módulo tiene versionado propio.

## Instalación

```sh
go get github.com/valianx/resilient-otel-go@main
```

Hasta el primer tag, Go fija una pseudoversión en tu go.mod.

[Guía técnica](docs/API.md) · [Arquitectura y reglas](docs/GOVERNANCE.md) · [Ejemplo ejecutable](example_test.go) · [Cómo aportar](CONTRIBUTING.md) · [Seguridad](SECURITY.md) · [Cambios](CHANGELOG.md) · [Licencia MIT](LICENSE)

## Ejemplo local

```go
package main

import (
    "context"
    "log/slog"
    "net/http"
    "net/http/httptest"
    "os"
    ro "github.com/valianx/resilient-otel-go"
)

func main() {
    ctx := context.Background()
    sdk, err := ro.New(ctx, ro.Config{Service:"demo", Console:os.Stdout})
    if err != nil { panic(err) }
    defer sdk.Shutdown(ctx)
    handler := sdk.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        sdk.Log(r.Context(), slog.LevelInfo, "consulta", map[string]any{
            "operation":"request", "target":"store", "password":"demo",
        })
        w.WriteHeader(204)
    }))
    handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}
```

En un servicio real crea el SDK una vez. Envuelve el handler con Middleware, usa `&http.Client{Transport:sdk.Transport(nil)}` para clientes y llama Shutdown tras drenar el servidor. El cierre es idempotente con un máximo de diez segundos o el plazo anterior del contexto. Revisa el error de cierre.

## Configuración y datos

- Console recibe un io.Writer opcional. Export activa OTLP gRPC para las tres señales. Configura OTEL_EXPORTER_OTLP_ENDPOINT en un colector de confianza. Se aplican las opciones estándar de los exportadores Go por señal. Export=false evita abrir exportadores. OTEL_SDK_DISABLED=true desactiva exportación y muestreo, la consola explícita se conserva.
- Service se obtiene de Config o de OTEL_SERVICE_NAME. Version y Environment son etiquetas del recurso. Sampling o bien OTEL_TRACES_SAMPLER_ARG admite 0 a 1. Por defecto el muestreo respeta el padre y usa 1 en trazas raíz.
- Se propaga TraceContext W3C. Baggage se habilita con Baggage=true solo entre servicios de confianza. No copies información personal en baggage. La propagación no limpia cabeceras de negocio ya presentes. No se interpreta B3.
- Se miden http.requests.total, http.requests.active y http.request.duration en ms. Los spans salientes llegan hasta las cabeceras de respuesta. El middleware expone Unwrap para http.ResponseController. No implementa todas las interfaces opcionales de ResponseWriter.
- La instrumentación omite rutas, consultas, cuerpos, cabeceras y texto de errores. Log aplica Scrubber.Fields antes de repartir a los destinos. Soporta map[string]any, []any y escalares. Redacta claves sensibles, patrones de credenciales y tipos desconocidos. ExtraSensitive añade coincidencias por subcadena normalizada. La profundidad y el número de campos están acotados. Objetos y listas se convierten en texto JSON para evitar cambios de tipo en índices de logs.
- Usa mensajes y nombres de campos constantes. Los patrones no identifican todos los secretos en texto libre, ni datos personales sin etiqueta. Evita pasar excepciones, JSON serializado y entradas sin validar. La protección cubre los datos procesados por esta API. No modifica otros loggers o proveedores globales.

## Pruebas

```powershell
go vet ./...
go test -cover ./...
```

Las pruebas levantan un receptor OTLP gRPC en loopback y comprueban las tres señales, la redacción, los ciclos, la propagación W3C, el cierre y el interruptor global. Para probar el uso conjunto, desde este directorio con el [cliente HTTP](https://github.com/valianx/resilient-http-go) en la carpeta hermana, crea un workspace temporal en PowerShell:

```powershell
$previous = $env:GOWORK
$work = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ([guid]::NewGuid().ToString()))
$http = (Resolve-Path ../resilient-http-go).Path
$otel = (Get-Location).Path
try {
    $env:GOWORK = Join-Path $work.FullName 'go.work'
    go -C $work.FullName work init $http $otel
    go test ./testdata/joint_test.go
} finally {
    $env:GOWORK = $previous
}
```

El caso conjunto simula 503 y 201 en un POST con idempotencia, comprueba el contexto saliente y revisa la consola. testdata queda fuera de la compilación habitual. El módulo HTTP no requiere este SDK.

## Alcance del puerto

Se estudiaron la distribución npm, los fuentes y las pruebas originales de scrub, propagación, serialización, consola y ciclo de vida. Esta versión usa context.Context, net/http y slog en lugar de interceptores Nest, AsyncLocalStorage y Winston. La instrumentación se conecta explícitamente. Quedan fuera OTLP HTTP/protobuf, autoinstrumentación de otros clientes, mecanismos de preload, captura de excepciones globales, algunos patrones del catálogo original, los procesadores para spans de terceros y la configuración dinámica de serialización. Baggage está apagado de forma predeterminada.

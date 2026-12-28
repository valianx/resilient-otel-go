# Cómo contribuir a resilient-otel-go

Mantén los proveedores aislados. Justifica cada dependencia y evita acoplar el SDK a un framework, backend de observabilidad o cliente HTTP concreto. Antes de cambiar la API o los valores predeterminados, abre una [propuesta](https://github.com/valianx/resilient-otel-go/issues/new/choose) con el problema y un ejemplo de uso. Para vulnerabilidades usa el [canal privado](SECURITY.md).

## Preparar el entorno

Instala Go 1.27.1 o compatible y Git. Haz un fork en GitHub, sustituye TU_USUARIO por tu cuenta y ejecuta estos comandos.

```sh
git clone https://github.com/TU_USUARIO/resilient-otel-go.git
cd resilient-otel-go
git remote add upstream https://github.com/valianx/resilient-otel-go.git
git switch -c fix/nested-fields
go mod download
go test ./...
```

Usa ramas feature/*, fix/*, docs/*, test/* o chore/*. Escribe el título del PR y los commits con Conventional Commits. Por ejemplo, `fix: ocultar credenciales en objetos anidados`.

## Preparar el cambio

1. Reproduce el fallo en un test que falle antes de corregirlo. Usa datos ficticios, httptest o transportes en memoria. Las pruebas deben pasar sin credenciales.
2. Prueba consola y OTLP. Verifica que los valores sensibles desaparezcan antes de exportar, que el contexto sea correcto y que Shutdown termine dentro del plazo.
3. Documenta en Go los símbolos públicos. Actualiza [la guía](docs/API.md), los ejemplos y [el registro de cambios](CHANGELOG.md) si cambia el comportamiento.
4. Ejecuta los controles locales. El detector de carreras requiere una plataforma compatible y compilador C. CI lo ejecuta en Linux.

```sh
gofmt -w .
go mod tidy
go mod verify
go vet ./...
go build ./...
go test -race -cover ./...
git diff --check
```

## Revisión y versiones

Abre un PR pequeño hacia main. Explica el motivo, compatibilidad, riesgos y resultados. Mantén la rama actualizada, espera el control `Go CI` y resuelve las conversaciones. La rama exige PR e historial lineal incluso para administradores. No exige un mínimo de aprobaciones externas. Usa squash o rebase. No se admiten pushes forzados ni borrar main.

El mantenedor revisa compatibilidad y CHANGELOG antes de crear un tag SemVer vX.Y.Z sobre el commit verificado. Documenta correcciones, adiciones y rupturas por separado. Cada módulo tiene su propio ciclo. Un merge no crea una versión automáticamente.

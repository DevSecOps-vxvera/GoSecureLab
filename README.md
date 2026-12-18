# Go Secure Lab · Cloud9 y GitHub Actions

Taller de desarrollo seguro con cuatro pedidos ficticios. La rama inicial contiene una regla de acceso para revisar y un error de cálculo. Los estudiantes corrigen el cálculo en su propia copia y revisan la autorización mediante sus pruebas. El workflow muestra resultados y cobertura en GitHub Actions. No hay despliegue.

## Preparación del docente

El repositorio del taller está en https://github.com/DevSecOps-vxvera/GoSecureLab

1. Conserva `main` como plantilla con el error de cálculo.
2. En Settings → Actions → General, comprueba que Actions esté habilitado según la política de tu cuenta.
3. Comparte el enlace del repositorio con los estudiantes. Cada uno trabaja en su fork y rama.
4. En Ubuntu comprueba `git --version` y `go version`. Se requiere Go 1.23 o posterior. Consulta https://go.dev/doc/install si hace falta.

## Estudiante

1. Abre el repositorio del docente en GitHub y pulsa Fork. Crea tu copia bajo tu cuenta.
2. En Cloud9 clona tu fork, reemplazando `TU_USUARIO`.

```bash
git clone https://github.com/TU_USUARIO/GoSecureLab.git
cd GoSecureLab
git switch -c estudiante-tu-nombre
go version
go build ./...
go test -v ./...
```

3. Lee `orders.go`, `access.go` y sus pruebas. La regla de descuento aplica 10% al subtotal. La regla de acceso permite al propietario autenticado consultar su pedido y deniega a otros usuarios y a quien no esté autenticado. La identidad del ejercicio es un dato simulado, que en una aplicación real debe proceder del servidor.
4. Corrige el cálculo en tu rama y revisa la autorización. Ejecuta `go test -v ./...` hasta que pasen las pruebas.
5. Envía los cambios.

```bash
git add orders.go
git commit -m "Completar reglas del taller"
git push -u origin HEAD
```

6. Abre Actions en tu fork y selecciona Go secure development lab. Si aparece un aviso para habilitar workflows, habilítalos. Revisa los trabajos y abre un pull request al docente si se solicita.

## Resultados

El workflow se activa con push y pull request. Comprueba formato, go vet, compilación, integridad de módulos, pruebas unitarias y cobertura. La versión inicial falla en las pruebas de descuentos de varias unidades. Las pruebas de acceso deben pasar. Consulta los logs de Unit tests and coverage y el resumen de cobertura.

## Revisión guiada

- Identifica la frontera de confianza y explica por qué la identidad debe provenir de una sesión verificada.
- Relaciona la autorización por objeto con OWASP Top 10:2025 A01 y ASVS 5.0 V8.
- Relaciona la regla de descuento con A06 y ASVS V2 sobre lógica de negocio.
- `go vet` detecta ciertos problemas estáticos. La revisión de seguridad requiere también criterio humano. Las pruebas cubren los casos definidos.

## API local opcional

```bash
go run ./cmd/server
```

Desde otra terminal

```bash
curl 'http://127.0.0.1:8080/quote?price=2500&quantity=2'
```

El servidor escucha solo en loopback. La función de acceso se revisa mediante las pruebas unitarias.

## Referencias

- https://top10.owasp.org/2025/
- https://asvs.owasp.org/
- https://docs.github.com/en/actions/tutorials/build-and-test-code/go

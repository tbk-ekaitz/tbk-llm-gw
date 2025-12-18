# TBK LLM Gateway

In-house LLM Gateway sencillo para gestionar acceso a OpenRouter con autenticación por IP local.

## Características

- **Autenticación por IP local**: Solo IPs en la red local (máscara /24) pueden acceder
- **API Keys permanentes y volátiles**:
  - **Permanente**: Una por IP (se sobreescribe al generar nueva)
  - **Volátiles**: Múltiples por IP, se eliminan al reiniciar el servidor
- **Contraseñas seguras**: Hash bcrypt, nunca en texto plano
- **Control de gasto**: Todas las API keys de una IP comparten contabilidad
- **CLI de administración**: Gestión de cuentas desde el servidor
- **Compatible con OpenAI API**: Usa el mismo formato que OpenAI/OpenRouter

## Arquitectura

```
cmd/
  server/main.go          # Servidor principal
  admin/main.go           # CLI de administración
internal/
  api/                    # HTTP handlers, middleware, routes
  auth/                   # Hashing de passwords, generación de API keys
  gateway/
    openrouter.go         # Cliente OpenRouter
    control.go            # Control de peticiones (placeholder extensible)
  storage/                # Persistencia de cuentas
  models/                 # Estructuras de datos
  config/                 # Configuración por env vars
```

## Instalación

```bash
# Clonar
git clone https://github.com/tbk-ekaitz/tbk-llm-gw.git
cd tbk-llm-gw

# Instalar dependencias
go mod tidy

# Compilar
make build

# O directamente
go build -o bin/server ./cmd/server
go build -o bin/admin ./cmd/admin
```

## Configuración

Copia `.env.example` a `.env` y ajusta:

```bash
cp .env.example .env
```

Variables de entorno:
| Variable | Default | Descripción |
|----------|---------|-------------|
| `PORT` | 8080 | Puerto del servidor |
| `ALLOWED_NETWORK` | 192.168.1.0/24 | Red local permitida (CIDR) |
| `OPENROUTER_API_KEY` | - | Tu API key de OpenRouter |
| `DATA_DIR` | ./data | Directorio para datos persistentes |

## Uso

### Iniciar el servidor

```bash
# Con variables de entorno
OPENROUTER_API_KEY=sk-or-v1-xxx ./bin/server

# O con .env cargado
source .env && ./bin/server
```

### Crear cuenta / Obtener API Key

La **primera petición** desde una IP crea la cuenta con la contraseña proporcionada.
Las siguientes peticiones requieren la misma contraseña.

```bash
# Crear/obtener API key PERMANENTE (una por IP, se sobreescribe)
curl -X POST http://localhost:8080/auth/key \
  -H "Content-Type: application/json" \
  -d '{"password": "tu_password_seguro", "key_name": "mi-app"}'

# Crear API key VOLÁTIL (múltiples por IP, se pierden al reiniciar)
curl -X POST http://localhost:8080/auth/key/volatile \
  -H "Content-Type: application/json" \
  -d '{"password": "tu_password_seguro", "key_name": "sesion-temp"}'
```

Respuesta:
```json
{
  "api_key": "tbk-xxxxxxxxxxxx",
  "is_new": true,
  "is_permanent": true,
  "message": "Account created with API key"
}
```

### Usar el Gateway (Compatible OpenAI)

```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer tbk-xxxxxxxxxxxx" \
  -d '{
    "model": "openai/gpt-4",
    "messages": [{"role": "user", "content": "Hola!"}]
  }'
```

### Ver información de cuenta

```bash
curl http://localhost:8080/v1/account \
  -H "Authorization: Bearer tbk-xxxxxxxxxxxx"
```

### Listar modelos disponibles

```bash
curl http://localhost:8080/v1/models \
  -H "Authorization: Bearer tbk-xxxxxxxxxxxx"
```

## Administración (desde el servidor)

```bash
# Listar todas las cuentas
./bin/admin list

# Ver detalles de una cuenta
./bin/admin info 192.168.1.0

# Eliminar una cuenta
./bin/admin delete 192.168.1.0

# Revocar una API key específica
./bin/admin revoke-key tbk-xxxxxxxxxxxx
```

## Seguridad

- **Contraseñas**: Se usa bcrypt con cost 12, nunca se almacenan en texto plano
- **API Keys**: Se generan con 32 bytes de entropía criptográfica
- **Red local**: Solo IPs en `ALLOWED_NETWORK` pueden acceder
- **POST para auth**: Las credenciales van en el body JSON, no en URL
- **HTTPS recomendado**: Para producción, usa un reverse proxy con TLS (nginx, caddy)

## Extensibilidad

### Control de peticiones

El archivo `internal/gateway/control.go` contiene la función `Control()` que recibe cada petición antes de enviarla a OpenRouter. Actualmente es un placeholder que pasa todo, pero puedes extenderlo para:

- Rate limiting por cuenta
- Límites de gasto
- Filtrado de contenido
- Restricción de modelos
- Límites de tokens

```go
func (c *Controller) Control(req *models.ChatRequest, account *models.Account) *models.ChatRequest {
    // Tu lógica aquí
    // Retorna nil para rechazar la petición
    return req
}
```

## TODO futuro

- [ ] Rate limiting configurable
- [ ] Límites de gasto por cuenta
- [ ] Dashboard web de uso
- [ ] Webhooks de eventos
- [ ] Caché de respuestas
- [ ] Soporte multi-proveedor (Anthropic, etc.)

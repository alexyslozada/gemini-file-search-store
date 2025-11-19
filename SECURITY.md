# Política de Seguridad

## 🔒 Manejo de Información Sensible

### API Keys y Credenciales

Este proyecto requiere una API key de Google Gemini para funcionar. **NUNCA** debes commitear credenciales en el código.

### ✅ Forma Correcta de Manejar API Keys

#### 1. Variable de Entorno (Recomendado)
```bash
export GEMINI_API_KEY="tu_api_key_aquí"
./gemini-markdown-search -folder="./docs"
```

#### 2. Archivo .env (Desarrollo Local)
```bash
# Crear archivo .env (ya está en .gitignore)
echo 'GEMINI_API_KEY=tu_api_key_aquí' > .env

# Cargar variables
source .env
./gemini-markdown-search -folder="./docs"
```

#### 3. Flag de Línea de Comandos (Uso Temporal)
```bash
./gemini-markdown-search -api-key="tu_api_key" -folder="./docs"
```

**ADVERTENCIA:** El flag `-api-key` puede quedar registrado en el historial de tu shell.

### ❌ Nunca Hagas Esto

```bash
# ❌ NO hardcodear API keys en el código
const apiKey = "AIzaSy..."

# ❌ NO commitear archivos .env
git add .env  # ¡MAL!

# ❌ NO usar os.Getenv() como default en flags
flag.StringVar(&key, "api-key", os.Getenv("KEY"), "...")  # Compila el valor en el binario
```

---

## 🛡️ Protecciones Implementadas

### 1. `.gitignore` Completo
El archivo `.gitignore` ya incluye:
```gitignore
# Environment variables
.env
.env.local
.env.*.local

# API keys and secrets
*.key
*.pem
credentials.json
```

### 2. Carga Segura de Configuración
```go
// ✅ Correcto: No compila valores en el binario
flag.StringVar(&cfg.APIKey, "api-key", "", "API Key de Gemini")
flag.Parse()

// Cargar de environment DESPUÉS de parse
if cfg.APIKey == "" {
    cfg.APIKey = os.Getenv("GEMINI_API_KEY")
}
```

### 3. `.env.example`
Archivo de ejemplo sin valores reales:
```env
GEMINI_API_KEY=your_api_key_here
```

---

## 🔍 Auditoría de Seguridad

### Verificar el Código

```bash
# Buscar posibles API keys en el código
grep -r -i "AIza" . --include="*.go"

# Verificar que el binario no contiene API keys
./gemini-markdown-search --help | grep "api-key"
# Debe mostrar: API Key de Gemini
# NO debe mostrar: (default "AIza...")

# Buscar información sensible
grep -r -E "(password|secret|token)" . --include="*.go" | grep -v "test"
```

### Verificar Git History

```bash
# Buscar API keys en el historial
git log --all --full-history -S "AIza"

# Ver todos los archivos commiteados
git ls-files
```

---

## 🚨 ¿Commiteaste una API Key por Error?

Si accidentalmente commiteaste una API key:

### 1. Revocar Inmediatamente
```bash
# Ve a Google Cloud Console
# https://console.cloud.google.com/apis/credentials
# Elimina o regenera la API key comprometida
```

### 2. Limpiar el Historial de Git

⚠️ **ADVERTENCIA**: Esto reescribe el historial de Git

```bash
# Opción A: Usar git-filter-repo (recomendado)
pip install git-filter-repo
git-filter-repo --replace-text <(echo 'AIzaSy...==>[REMOVED]')

# Opción B: Usar BFG Repo-Cleaner
java -jar bfg.jar --replace-text passwords.txt your-repo.git

# Opción C: Forzar push (si es tu repo personal)
git push origin --force --all
```

### 3. Notificar al Equipo
Si trabajas en equipo, notifica que hiciste un force push y que deben hacer:
```bash
git fetch origin
git reset --hard origin/main
```

---

## 📋 Checklist de Seguridad

Antes de hacer commit:

- [ ] No hay API keys en el código
- [ ] No hay passwords o tokens hardcodeados
- [ ] `.env` está en `.gitignore`
- [ ] `.env.example` no contiene valores reales
- [ ] El binario no muestra API keys en `--help`
- [ ] Tests no contienen credenciales reales

Antes de hacer push público:

- [ ] Revisé `git diff` completo
- [ ] Ejecuté `git log -p` para ver cambios
- [ ] Verifiqué que no hay archivos sensibles con `git ls-files`
- [ ] El README no contiene credenciales

---

## 🔐 Mejores Prácticas

### 1. Usar Gestores de Secretos

Para producción, considera:

- **Gestores de Secretos en la Nube**:
  - Google Secret Manager
  - AWS Secrets Manager
  - Azure Key Vault
  - HashiCorp Vault

- **Gestores Locales**:
  - `pass` (Unix password manager)
  - `keychain` (macOS)
  - `1Password CLI`
  - `Bitwarden CLI`

### 2. Variables de Entorno por Ambiente

```bash
# Desarrollo
export GEMINI_API_KEY="dev_key"

# Staging
export GEMINI_API_KEY="staging_key"

# Producción
export GEMINI_API_KEY="prod_key"
```

### 3. Rotación de Credenciales

Rota tus API keys regularmente:
- Desarrollo: Cada 90 días
- Producción: Cada 30 días
- Después de cualquier exposición: Inmediatamente

### 4. Principio de Menor Privilegio

- Usa API keys con permisos mínimos necesarios
- Crea API keys específicas por ambiente
- Revoca API keys cuando ya no se usen

---

## 📞 Reportar Vulnerabilidades

Si encuentras una vulnerabilidad de seguridad:

1. **NO** abras un issue público
2. Envía un email a: [tu-email-de-seguridad]
3. Incluye:
   - Descripción de la vulnerabilidad
   - Pasos para reproducirla
   - Impacto potencial
   - Solución propuesta (opcional)

Responderemos en menos de 48 horas.

---

## 📚 Referencias

- [OWASP API Security Top 10](https://owasp.org/www-project-api-security/)
- [Google Cloud Security Best Practices](https://cloud.google.com/security/best-practices)
- [GitHub Security Best Practices](https://docs.github.com/en/code-security)
- [Git Secrets Tool](https://github.com/awslabs/git-secrets)

---

**Última actualización:** 2025-01-19

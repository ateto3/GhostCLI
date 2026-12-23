#!/bin/bash
# view_project.sh - Muestra todo el código fuente de GhostCLI excluyendo binarios y archivos sensibles
# Uso: chmod +x view_project.sh && ./view_project.sh > project_dump.txt

# Lista de archivos/directorios a ignorar (rutas relativas desde la raíz del proyecto)
IGNORE_PATTERNS=(
    "*.log"
    "*.exe"
    "*.lua"
    "ghostcli"           # el binario compilado
    "main"               # otro binario
    "ca.crt"
    "ca.key"
    "*.pem"
    "go.sum"
    ".git/"
    "test/fixtures/"
    "*.ghost"
    ".gitignore"
    "view_project.sh"   # este mismo script
    "run_tests.sh"
    "project_dump.txt"
    "fuzzer_grpc.pb.go"
    "fuzzer.pb.go"
)

# Construir expresión para find
FIND_CMD="find . -type f"
for pattern in "${IGNORE_PATTERNS[@]}"; do
    FIND_CMD+=" ! -name '$pattern'"
done
FIND_CMD+=" ! -path '*/.git/*'"
FIND_CMD+=" ! -path '*/test/fixtures/*'"

echo "===== GHOSTCLI PROJECT DUMP ====="
echo "Fecha: $(date)"
echo "Directorio: $(pwd)"
echo "=================================="
echo ""

eval "$FIND_CMD" | sort | while read -r file; do
    # Saltar si es binario
    if file "$file" | grep -qE "ELF|Mach-O|executable|binary"; then
        continue
    fi
    
    echo ""
    echo "============================================================"
    echo "FILE: $file"
    echo "============================================================"
    cat "$file" 2>/dev/null
    echo ""
done

echo ""
echo "===== END OF DUMP ====="
#!/bin/bash
# Fix missing imports in all packages
for file in async/*.go audit/*.go event/*.go secrets/*.go validation/*.go; do
  if [ -f "$file" ]; then
    echo "Fixing $file"
    # Add missing imports based on what's used
    if grep -q "uuid\." "$file" && ! grep -q '"github.com/google/uuid"' "$file"; then
      sed -i '' 's|"time"|"time"\n\n\t"github.com/google/uuid"|' "$file"
    fi
    if grep -q "json\." "$file" && ! grep -q '"encoding/json"' "$file"; then
      sed -i '' 's|"context"|"context"\n\t"encoding/json"|' "$file"
    fi
    if grep -q "strings\." "$file" && ! grep -q '"strings"' "$file"; then
      sed -i '' 's|"time"|"time"\n\t"strings"|' "$file"
    fi
    if grep -q "sync\." "$file" && ! grep -q '"sync"' "$file"; then
      sed -i '' 's|"time"|"time"\n\t"sync"|' "$file"
    fi
  fi
done

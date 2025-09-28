#!/bin/bash

# Fix all .json() calls after apiRequest
echo "Fixing .json() calls in all Vue, JS and TS files..."

# Pattern 1: const response = await apiRequest(...) followed by const data = await response.json()
find src -type f \( -name "*.vue" -o -name "*.js" -o -name "*.ts" \) -exec sed -i \
  -e '/const response = await apiRequest/,/const data = await response\.json()/{ 
    s/const response = await apiRequest/const data = await apiRequest/
    /const data = await response\.json()/d
  }' {} \;

# Pattern 2: const response = await apiRequest(...) followed by response.json()
find src -type f \( -name "*.vue" -o -name "*.js" -o -name "*.ts" \) -exec sed -i \
  -e 's/const response = await apiRequest(\(.*\))/const data = await apiRequest(\1)/g' \
  -e 's/await response\.json()/data/g' \
  -e 's/return await response\.json()/return data/g' \
  -e 's/= await response\.json()/= data/g' {} \;

# Pattern 3: Direct response.json() calls after apiRequest
find src -type f \( -name "*.vue" -o -name "*.js" -o -name "*.ts" \) -exec sed -i \
  -e 's/\.then(response => response\.json())//g' \
  -e 's/\.then(res => res\.json())//g' {} \;

# Pattern 4: Fix if (!response.ok) checks - these don't work anymore
find src -type f \( -name "*.vue" -o -name "*.js" -o -name "*.ts" \) -exec sed -i \
  -e '/if (!response\.ok)/,+3d' \
  -e '/if (!data\.ok)/,+3d' {} \;

echo "Fix complete!"
echo "Files processed:"
find src -type f \( -name "*.vue" -o -name "*.js" -o -name "*.ts" \) | wc -l
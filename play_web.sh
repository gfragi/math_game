#!/bin/bash
# Εκκίνηση τοπικού server και άνοιγμα του παιχνιδιού στον browser
DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null 2>&1 && pwd )"
cd "$DIR"

echo "=========================================================="
echo "🌟 Η Σχολική μου Τσάντα: Μαθηματικά & Γλώσσα (Web Version) 🌟"
echo "=========================================================="
echo "Εκκίνηση τοπικού server στο http://localhost:8080 ..."

# Build wasm if missing
if [ ! -f "web/game.wasm" ]; then
    echo "Μεταγλώττιση σε WebAssembly..."
    GOOS=js GOARCH=wasm go build -o web/game.wasm .
fi

if [ ! -f "web_server" ]; then
    go build -o web_server ./cmd/server
fi

./web_server &
SERVER_PID=$!

sleep 0.8
echo "Άνοιγμα του browser..."
open "http://localhost:8080" 2>/dev/null || xdg-open "http://localhost:8080" 2>/dev/null

echo "Το παιχνίδι τρέχει! (Πατήστε Ctrl+C στο τερματικό για τερματισμό)"
wait $SERVER_PID

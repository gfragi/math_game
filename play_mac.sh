#!/bin/bash
# Άμεση εκτέλεση στο Mac
DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null 2>&1 && pwd )"
cd "$DIR"

if [ ! -f "math_game" ]; then
    echo "Μεταγλώττιση native Mac app..."
    go build -o math_game .
fi

./math_game

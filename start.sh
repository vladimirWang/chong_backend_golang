#!/bin/bash

cd vue-go-test
npm run dev &
FRONTEND_PID=$!

trap "kill $FRONTEND_PID 2>/dev/null" EXIT
cd ../
air

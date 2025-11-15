#!/bin/bash

export PYTHONPATH="${PYTHONPATH}:$(pwd)"

echo "Starting VK Stub service..."
uvicorn main.main:app --host 0.0.0.0 --port 8001 --reload


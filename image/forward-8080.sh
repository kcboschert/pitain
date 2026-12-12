#!/bin/bash
# Relay 127.0.0.1:8080 -> llamacpp:8080.
# Run this in the Pi container so pi-warden can reach the llama.cpp backend
# through loopback (pi-typesafe only accepts http:// on loopback hosts).
exec socat TCP-LISTEN:8080,bind=127.0.0.1,reuseaddr,fork TCP:llamacpp:8080

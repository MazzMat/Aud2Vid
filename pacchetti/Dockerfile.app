FROM ubuntu:22.04
RUN apt-get update && apt-get install -y --no-install-recommends build-essential pkg-config ca-certificates libgtk-3-dev libwebkit2gtk-4.1-dev xvfb xauth x11-utils imagemagick && rm -rf /var/lib/apt/lists/*

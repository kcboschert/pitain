FROM debian:stable-slim

RUN <<EOF
  set -ex
  apt-get update
  apt-get install -y extrepo
  extrepo enable mise
  apt-get remove -y --auto-remove extrepo
  apt-get update
  apt-get install -y \
    build-essential \
    curl \
    dnsutils \
    git \
    iputils-ping \
    libicu76 \
    mise \
    net-tools \
    socat
  rm -rf /var/lib/apt/lists/*
EOF

WORKDIR /root

ENV EDITOR=nvim

COPY image/mise_config.toml /etc/mise/config.toml

RUN echo 'eval "$(mise activate bash)"' >> "$HOME/.bashrc" && mise bootstrap

COPY image/forward-8080.sh /usr/local/bin/forward-8080.sh
COPY image/entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod 0755 /usr/local/bin/forward-8080.sh /usr/local/bin/entrypoint.sh && ls -l /usr/local/bin

STOPSIGNAL SIGKILL

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["bash"]

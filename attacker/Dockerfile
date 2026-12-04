FROM kalilinux/kali-rolling

RUN apt-get update -qq && \
    apt-get install -y nmap hydra curl netcat-openbsd iputils-ping python3 --no-install-recommends && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/

WORKDIR /attacks

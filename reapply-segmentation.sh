#!/bin/bash
# Re-adds the HQ <-> Station A firewall rules after a Docker Desktop restart.
# The rules live in Docker's VM, so they are wiped every time Docker restarts.

echo "Reapplying HQ <-> Station A segmentation rules..."

docker run --rm --privileged --pid=host justincormack/nsenter1 \
  /bin/sh -c '
    nft insert rule ip filter DOCKER-USER ip saddr 172.19.0.0/16 ip daddr 172.18.0.0/16 drop
    nft insert rule ip filter DOCKER-USER ip saddr 172.18.0.0/16 ip daddr 172.19.0.0/16 drop
    echo "--- Current DOCKER-USER chain ---"
    nft list chain ip filter DOCKER-USER
  '

echo "Done."

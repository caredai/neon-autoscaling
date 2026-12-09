ARG DISTROLESS_IMG_TAG=replaceme
ARG DISTROLESS_IMG_SHA=replaceme

# NOTE: This must match CA's builder/Dockerfile:
# https://github.com/kubernetes/autoscaler/blob/<GIT_TAG>/builder/Dockerfile
FROM golang:1.26.12@sha256:805f66418d40714e1e2d270cf9f67d6e5e058bb059f0a39d3e51e924b27e33a8 AS builder

WORKDIR /workspace

COPY ca.branch ca.branch
COPY ca.commit ca.commit
COPY ca-core.tag ca-core.tag

# Download the repo. It's... quite large, but thankfully this should get cached
RUN git clone -b `cat ca.branch` https://github.com/kubernetes/autoscaler
RUN CA_GIT_TAG=`cat ca.commit` && cd autoscaler && git reset --hard $CA_GIT_TAG

# In 1.37, CA's core (listers, simulator, core loop) is the separate module
# sigs.k8s.io/cluster-autoscaler; the patch applies to it, at the version CA's
# go.mod requires (ca-core.tag), which the build then uses in its place.
RUN git clone --depth 1 -b `cat ca-core.tag` https://github.com/kubernetes-sigs/cluster-autoscaler core \
    && grep -q "sigs.k8s.io/cluster-autoscaler `cat ca-core.tag`" autoscaler/cluster-autoscaler/go.mod

# Only ADD the patch after downloading, to avoid wrecking the cache
COPY ca.patch ca.patch
RUN git -C core apply ../ca.patch \
    && cd autoscaler/cluster-autoscaler \
    && go mod edit -replace sigs.k8s.io/cluster-autoscaler=/workspace/core

RUN cd autoscaler/cluster-autoscaler \
    && CGO_ENABLED=0 go build -o ../../cluster-autoscaler main.go
#      ^^^^^^^^^^^^^
# Note: If we don't disable cgo, the final binary will be dynamically linked. This doesn't work with
# the final distroless base image we use, because the binary will require `ld` or some equivalent,
# which doesn't exist.
#
# There are other ways of solving this (see: https://www.arp242.net/static-go.html), but the easiest
# thing is to just disable cgo.

# We're done building. Copy the binary over into the final product.
#
# This is adapted from CA's Dockerfile.amd64, here:
# https://github.com/kubernetes/autoscaler/blob/cluster-autoscaler-1.24.1/cluster-autoscaler/Dockerfile.amd64
# modified in a way to use gcr.io/distroless/static:nonroot without specifying the architecture.

FROM gcr.io/distroless/static:$DISTROLESS_IMG_TAG$DISTROLESS_IMG_SHA

WORKDIR /
COPY --from=builder /workspace/cluster-autoscaler .
CMD ["/cluster-autoscaler"]

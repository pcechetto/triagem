# Catalog of the Rancher extension: a Helm repository with one chart and the files of the
# extension. An admin imports it in Extensions > Manage Extension Catalogs.
#
#   make rancher-catalog                          # builds the context, bin/rancher-catalog/
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG TARGETARCH
LABEL org.opencontainers.image.title="triagem-rancher" \
      org.opencontainers.image.description="Catalog of the triagem extension for Rancher" \
      org.opencontainers.image.source="https://github.com/pcechetto/triagem" \
      org.opencontainers.image.licenses="Apache-2.0"
COPY LICENSE THIRD_PARTY_NOTICES /
COPY server-${TARGETARCH} /rancher-catalog
COPY www /www
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/rancher-catalog"]

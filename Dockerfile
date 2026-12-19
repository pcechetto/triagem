# Image of the webhook mode (triagem serve). It builds nothing: it takes the binary
# from the Linux package of "make release", so the image runs the same file that was
# attested and published in the release.
#
#   make image                                    # local architecture
FROM scratch AS package
ARG TARGETARCH
ADD dist/triagem_*_linux_${TARGETARCH}.tar.gz /

# Only CA certificates, time zones and a nonroot user: no shell and no package manager.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.title="triagem" \
      org.opencontainers.image.description="Read-only evidence collection for Kubernetes incidents" \
      org.opencontainers.image.source="https://github.com/pcechetto/triagem" \
      org.opencontainers.image.licenses="Apache-2.0"
COPY --from=package /triagem_*/LICENSE /triagem_*/THIRD_PARTY_NOTICES /
COPY --from=package /triagem_*/triagem /triagem
# A number, not a name: the kubelet needs it to check runAsNonRoot.
USER 65532:65532
ENTRYPOINT ["/triagem"]

FROM bufbuild/buf:1.76.0@sha256:d81ef436d89faaffda2f5241ebccc9e4a5a9c3aed626a2dab1a54086b01487ed AS compiler
FROM edgeatlas-plugins AS plugins
FROM edgeatlas-web-tools
COPY --from=plugins /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=compiler /usr/local/bin/buf /usr/local/bin/
COPY --from=plugins /go/bin/protoc-gen-* /usr/local/bin/
ENV PATH="/web/node_modules/.bin:${PATH}"
WORKDIR /workspace
ENTRYPOINT ["buf"]

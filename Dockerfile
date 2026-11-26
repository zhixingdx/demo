FROM scratch
COPY course /course
USER 65532:65532
ENTRYPOINT ["/course", "-conf", "/config"]

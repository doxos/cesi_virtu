# Image autonome (binaire Go statique), aucune image de base à télécharger
FROM scratch
COPY cesi-bomber /cesi-bomber
EXPOSE 8080
USER 65534:65534
ENTRYPOINT ["/cesi-bomber"]

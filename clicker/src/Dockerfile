# Image autonome (binaire Go statique), aucune image de base à télécharger
FROM scratch
COPY cesi-clicker /cesi-clicker
EXPOSE 8080
USER 65534:65534
ENTRYPOINT ["/cesi-clicker"]

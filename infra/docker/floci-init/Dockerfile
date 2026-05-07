FROM hashicorp/terraform:1.7

WORKDIR /app

COPY infra/terraform .

COPY infra/docker/floci-init/wait-and-apply.sh /wait-and-apply.sh
RUN chmod +x /wait-and-apply.sh

ENTRYPOINT ["/wait-and-apply.sh"]
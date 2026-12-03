# Official nginx image (stable branch, Alpine based).
# It already provides: the nginx user/group, envsubst, mime.types,
# and access/error logs redirected to the container's stdout/stderr.
FROM nginx:1.28-alpine

# openssl is not included in the official image; needed to generate
# the self-signed certificate on first start
RUN apk add --no-cache openssl

# Copy configuration files from host to container
COPY conf/nginx.conf /etc/nginx/templates/nginx.conf.template
COPY tools/nginx_setup.sh /usr/local/bin/

# Set permissions
RUN chmod +x /usr/local/bin/nginx_setup.sh

# Document which port the container uses (just document!)
EXPOSE 443

# Replace the image's default entrypoint with our own setup script
# (renders the config, generates the certificate, starts nginx)
ENTRYPOINT ["/usr/local/bin/nginx_setup.sh"]

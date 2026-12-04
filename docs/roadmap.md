# Future enhancements

This page captures ideas that are not implemented yet; it is a lightweight project
backlog, not a release commitment.

## MPC add-on control utility

Add a small utility that can be opened from the MPC menu or plugin manager to:

- Show whether the relay is running and its current port.
- Start and stop the relay.
- Turn automatic startup on or off.
- Change the relay port and apply the new setting.

Keep privileged process control local to the MPC utility. Do not add start, stop, or
configuration endpoints to the relay's unauthenticated LAN API. Automatic startup is
currently enabled whenever the controller script loads.

## HTTPS and optional web authentication

The relay is a Go HTTP server, so it can serve HTTPS using Go's standard TLS support.
Explore a simple way to provide or generate a certificate and private key on the MPC,
then make HTTPS and authentication manageable for the user. A self-signed certificate
would encrypt traffic, but browsers will warn until the certificate is trusted on each
client. Its name must also match the hostname or address used to open the page.

If authentication is added, protect both state and command endpoints. Basic
authentication should only be used over HTTPS; it does not encrypt credentials over
the current plain HTTP connection.

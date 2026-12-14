# Sidekick behind MPC Gateway

For a real login and an encrypted connection, put Sidekick behind
[MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway) by jacob-sabella. It's one
password and one HTTPS address in front of every add-in you run.

1. Install MPC Gateway and change its password (the default is `mpc`).
2. In Sidekick's `sidekick.conf`, set `bind=127.0.0.1`, so Sidekick can only be reached
   through the gateway, and restart the relay and the MPC app.
3. Open the gateway at `https://<local-ip>`. Sidekick is listed there, at
   `https://<local-ip>:16740`: the gateway gives each add-in its own port, the add-in's port
   plus 10000.

Not tested with Sidekick yet.


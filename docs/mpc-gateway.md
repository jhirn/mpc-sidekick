# Sidekick behind MPC Gateway

Sidekick ships open to your network: no password, plain HTTP. For a login and an encrypted
connection, put it behind [MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway) by
jacob-sabella: one password and one HTTPS address in front of every add-on you run.

1. Install MPC Gateway, open it on the network (its installer asks; installed from the Plugin
   Manager, set `bind=0.0.0.0` on the gateway's Settings page) and change its password (the
   default user and password are `mpc`).
2. Close Sidekick's own door, so it can only be reached through the gateway: in
   `/data/mpc-addins/sidekick/sidekick.conf` set `bind=127.0.0.1`, then restart the relay
   (`sh /data/mpc-addins/sidekick/relay.sh restart`) and the MPC app.
3. Open the gateway at `https://<local-ip>` (or the MPC's name, such as
   `https://mpc-live-iii.local`) and log in. Sidekick is listed there and opens at
   `https://<local-ip>/sidekick/`: on the gateway's own address, under its own path.

Behind the gateway its password is the lock, so Sidekick's own pairing doesn't apply.

## The certificate warning

HTTPS on a home network means a certificate your devices don't know, so browsers warn the first
time. That comes with the gateway, not with Sidekick: you can tap past the warning, or install
the gateway's certificate on each device to make it go away. The gateway's
[instructions](https://github.com/jacob-sabella/mpc-addin-gateway#the-certificate-warning) cover
both. On an iPad this is the same chore that made us leave HTTPS out of Sidekick itself (see
[security.md](security.md)), which is why it's optional.

To go back to Sidekick on its own, set `bind=0.0.0.0` again and restart the relay and the MPC app.

Tested end to end on an MPC Live III (MPC OS 3.10.1), 2026-12-14.

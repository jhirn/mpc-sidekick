# Sidekick behind MPC Gateway

Sidekick ships open to your network: no password, plain HTTP. For a login and an encrypted
connection, put it behind [MPC Gateway](https://github.com/jacob-sabella/mpc-addin-gateway) by
jacob-sabella: one password and one HTTPS address in front of every add-on you run.

1. Install MPC Gateway, open it on the network (its installer asks; installed from the Plugin
   Manager, set `bind=0.0.0.0` on the gateway's Settings page) and change its password (the
   default user and password are `mpc`).
2. Open the gateway at `https://<local-ip>` (or the MPC's name, such as
   `https://mpc-live-iii.local`) and log in. Sidekick is listed there and opens at
   `https://<local-ip>/sidekick/`: on the gateway's own address, under its own path.
3. Close Sidekick's own door: in Sidekick, opened through the gateway, turn on
   **Settings > Security > HTTPS only**. From then on, `http://<local-ip>:6740` is sent to the
   gateway's address, and nothing gets in without the gateway's password. (It can only be
   turned on through the gateway, so you know the gateway works first.)

Pairing still applies behind the gateway, and it's at its strongest there: the gateway's password
says who knows it, pairing says which devices someone at the MPC approved, and over HTTPS the
pairing cookie can't be copied off the network. (A gateway left on its default password is
still guarded by pairing.)

## The certificate warning

HTTPS on a home network means a certificate your devices don't know, so browsers warn the first
time. That comes with the gateway, not with Sidekick: you can tap past the warning, or install
the gateway's certificate on each device to make it go away. The gateway's
[instructions](https://github.com/jacob-sabella/mpc-addin-gateway#the-certificate-warning) cover
both. On an iPad this is the same chore that made us leave HTTPS out of Sidekick itself (see
[security.md](security.md)), which is why it's optional.

## Going back, or getting back in

To go back to Sidekick on its own, turn **HTTPS only** off in Settings > Security.

If the gateway stops working or you forget its password while HTTPS only is on, Sidekick can't
be reached from the network. To get it back, over SSH:

```sh
sh /data/mpc-addins/sidekick/relay.sh https-off
```

or uninstall Sidekick and install it again. Uninstalling MPC Gateway also turns HTTPS only off:
Sidekick only enforces it while the gateway is installed.

For a stricter setup, you can also make Sidekick listen on the MPC only: `bind=127.0.0.1` in
`/data/mpc-addins/sidekick/sidekick.conf`, then `sh /data/mpc-addins/sidekick/relay.sh restart`.
Then nothing on the network reaches it at all, not even to be redirected.

Tested end to end on an MPC Live III (MPC OS 3.10.1), 2026-12-14.

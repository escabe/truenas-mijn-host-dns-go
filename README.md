# TrueNAS mijn.host shell ACME DNS-Authenticator

Simple Go CLI compatible with TrueNAS [`shell` ACME DNS-Authenticators](https://www.truenas.com/docs/scale/25.10/scaletutorials/credentials/certificates/addacmescale/#adding-an-authenticator-with-a-shell-script) for [mijn.host](https://mijn.host) domains.

Tools like [acme.sh](https://acme.sh) are brilliant, but not directly easily usable with TrueNAS' sparsly documented `shell` ACME DNS-Authenticators (see my understand [below](#truenas-shell-acme-dns-authenticators---as-i-understand-them)) as [acme.sh](https://acme.sh) just performs the entire flow whereas TrueNAS ([as I understand it](#truenas-shell-acme-dns-authenticators---as-i-understand-them)) performs part of the request itself and then your script only needs to perform two specific operations.

Performing those two operations is so much easier (in my humble opinion) to do in a simple Go application rather than working with shell scripts; hence this simple tool.

## Usage

* Requires `.mijn-host-api-key` file in the home directory of the user under which the command runs containing your [mijn.host](https://mijn.host) API key.
* Logging is written to `mijn-host-dns.log` in the home directory.

## TrueNAS `shell` ACME DNS-Authenticators - as I understand them

*   While they call it a "shell script", it does not have to be a "shell script" at all, any executable can do. For example a Go binary.

*   TrueNAS kicks off the entire ACME request.

*   At some point that the DNS entries needs to be created it calls the configured "shell script" as:

    ```bash
    /location/to/your/script set "<domain>" "<name>" "<value>"
    ```
    
    Where

    * `<domain>` is your domain, e.g. `example.com`.
    * `<name>` is the DNS record to create, so typically `_acme-challenge.<domain>`, e.g. `_acme-challenge.example.com`.
    * `value` is the value for the DNS record to set, i.e. whatever Let's Encrypt told TrueNAS to set the record to.

    And your "script" is then supposed to indeed create that entry with that value.

*   Upon failure or successfull completion it call:

    ```bash
    /location/to/your/script unset "<domain>" "<name>" "<value>"
    ```

    Where your "script" should then remove the record again.


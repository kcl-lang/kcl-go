@deprecated(version="1.16", reason="use Server instead", strict=False)
schema OldServer:
    """
    OldServer is the server of the first API version.

    Attributes
    ----------
    address: str, required
        The address the server listens on.
    """
    address: str

@deprecated
schema LegacyBackup:
    path: str

schema Server:
    """
    Server is a long-running service.

    Attributes
    ----------
    name: str, required
        The name of the service.
    hostname: str, required
        The host name of the service.
    port: int, optional
        The port of the service.
    previous: OldServer, optional
        The server this one replaces.
    """
    name: str
    @deprecated(version="2.0", reason='use "name" | "address"')
    hostname: str
    @deprecated(version="1.2", reason="use ports")
    port?: int
    ports?: [int]
    @deprecated
    debug?: bool
    previous?: OldServer
    @deprecated(reason="backups are managed by the platform")
    backup?: LegacyBackup

import network
import units

schema Server:
    """
    Server is a long-running service.

    Attributes
    ----------
    name: str
        The name of the server.
    ports: [network.Port]
        The ports the server listens on.

    Examples
    --------
    server = Server {
        name = "web"
        ports = [{port = 8080}]
    }
    """
    kind: "Server" = "Server"
    name: str
    ports: [network.Port]
    routes?: [Route]
    backend?: network.Backend | str
    debug?: bool = False
    weight?: float = 0.5
    replicas?: 1 | 2 | 3 = 1
    timeout?: int | "none" | "default" = "none"
    memory?: 1Gi | 2Gi = 1Gi
    cpu?: units.NumberMultiplier = 100m
    args?: [str] = ["--quiet"]
    labels?: {str:str}
    extra?: any
    # These defaults aren't literals.
    host?: str = name
    url?: str = "https://${name}"
    fallback?: network.Backend = network.Backend {host = "localhost"}

schema Route:
    path: str
    routes?: [Route]

schema Limits:
    [resource: str]: int
    cpu: int

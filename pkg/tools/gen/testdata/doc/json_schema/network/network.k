schema Port:
    """
    Port is a network port.
    """
    port: int = 80
    protocol: "TCP" | "UDP" = "TCP"

schema Backend:
    """
    Backend is an upstream server.
    """
    host: str
    port?: Port

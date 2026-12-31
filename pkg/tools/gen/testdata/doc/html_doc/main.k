schema Server:
    """Server listens on <host>:<port>.

    See **notes** and 文档.

    A description can include <script>alert(1)</script>.

    Attributes
    ----------
    host: str
        The host of the server.
        Use <host> as the placeholder.
    port: Port | int
        The port of the server.
    """
    host: str
    port: Port | int = 80

schema Port:
    number: int

schema My_Schema:
    value: str

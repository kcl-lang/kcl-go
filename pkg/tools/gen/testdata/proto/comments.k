schema Service:
    r"""
    A Service runs replicas of a container image.

    The replicas are spread over the zones:

        zones: ["a", "b"]

    Attributes
    ----------
    name : str, required
        The name of the service.
    replicas : int, required
        The number of replicas.
    image : str, required
        The container image.
    ports : {str:int}, required
        The ports that the service listens on,
        by name.
    labels : [str], required
        The labels of the service.
    zones : [str], required
        The zones of the service,
        in order of preference.
    source : ServiceSourceOneOf0 | ServiceSourceOneOf1 | ServiceSourceOneOf2 | ServiceSourceOneOf3 | ServiceSourceOneOf5, required
        Where the configuration of the service comes from.
    protocol : "TCP" | "UDP", required
    filter : str, required
        Only these services may call the service, e.g. "frontend". A ""\" in a
        comment can't end the docstring, and \d+ or ${name} are kept as written.
    description : str, optional
        An optional field.
    """

    name: str
    replicas: int
    image: str
    ports: {str:int}
    labels: [str]
    zones: [str]
    source: ServiceSourceOneOf0 | ServiceSourceOneOf1 | ServiceSourceOneOf2 | ServiceSourceOneOf3 | ServiceSourceOneOf5
    $protocol: "TCP" | "UDP"
    $filter: str
    description?: str

schema Config:
    data: str

schema Endpoint:
    r"""
    Endpoint

    Attributes
    ----------
    host : str, required
        The host name.
    port : int, required
    protocol : "TCP" | "UDP", required
        The protocol of the endpoint.
    """

    host: str
    port: int
    $protocol: "TCP" | "UDP"

schema Ping:
    r"""
    A Ping has no fields.
    """


schema Rule:
    r"""
    A Rule matches requests.

    Attributes
    ----------
    path : str, required
    action : "ACTION_UNSPECIFIED", required
        The action to take.
    target : RuleTargetOneOf0 | RuleTargetOneOf1 | RuleTargetOneOf2, required
    """

    path: str
    action: "ACTION_UNSPECIFIED"
    target: RuleTargetOneOf0 | RuleTargetOneOf1 | RuleTargetOneOf2

schema Rule_Match:

type Rule_Action = "ACTION_UNSPECIFIED"
# A Protocol is a network protocol.
type Protocol = "TCP" | "UDP"
type Status = "STATUS_UNSPECIFIED"
schema ServiceSourceOneOf0:
    r"""
    Where the configuration of the service comes from.

    Attributes
    ----------
    config : Config, required
        The configuration, inline.
    """

    config: Config

schema ServiceSourceOneOf1:
    r"""
    Where the configuration of the service comes from.

    Attributes
    ----------
    config_ref : str, required
        The name of a stored configuration.
    """

    config_ref: str

schema ServiceSourceOneOf2:
    r"""
    Where the configuration of the service comes from.

    Attributes
    ----------
    config_url : str, required
        The URL of the configuration.
    """

    config_url: str

schema ServiceSourceOneOf3:
    r"""
    Where the configuration of the service comes from.

    Attributes
    ----------
    config_data : str, required
        The configuration, encoded.
    """

    config_data: str

schema ServiceSourceOneOf5:
    r"""
    Where the configuration of the service comes from.

    Attributes
    ----------
    config_path : str, required
    """

    config_path: str

schema RuleTargetOneOf0:
    host: str

schema RuleTargetOneOf1:
    r"""
    RuleTargetOneOf1

    Attributes
    ----------
    url : str, required
        The URL of the target.
    """

    url: str

schema RuleTargetOneOf2:
    service: str


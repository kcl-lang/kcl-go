schema Event:
    r"""
    Event

    Attributes
    ----------
    name : str, required
    create_time : str, required
    ttl : str, required
    update_mask : str, required
    labels : {str:any}, required
    args : [any], required
    payload : any, required
    nothing : "NULL_VALUE", required
    empty : {str:any}, required
    detail : any, required
    enabled : bool, required
        Wrappers, also referenced with a leading dot.
    description : str, required
    checksum : str, required
    replicas : int, required
    size : int, required
    port : int, required
    offset : int, required
    ratio : float, required
    score : float, required
    history : [str], required
        As repeated, map, optional and oneof fields.
    annotations : {str:any}, required
    owner : str, optional
    cleared : "NULL_VALUE", optional
    expiration : EventExpirationOneOf0 | EventExpirationOneOf1, required
    """

    name: str
    create_time: str
    ttl: str
    update_mask: str
    labels: {str:any}
    args: [any]
    payload: any
    nothing: "NULL_VALUE"
    empty: {str:any}
    detail: any
    enabled: bool
    description: str
    checksum: str
    replicas: int
    size: int
    port: int
    offset: int
    ratio: float
    score: float
    history: [str]
    annotations: {str:any}
    owner?: str
    cleared?: "NULL_VALUE"
    expiration: EventExpirationOneOf0 | EventExpirationOneOf1

schema Schedule:
    slot: Schedule_Duration
    timeout: str

schema Schedule_Duration:
    r"""
    A message declared in the file shadows the well-known type with the
    same name, as in protobuf.

    Attributes
    ----------
    minutes : int, required
    """

    minutes: int

schema EventExpirationOneOf0:
    expire_time: str

schema EventExpirationOneOf1:
    expire_after: str


schema Event:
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
    minutes: int

schema EventExpirationOneOf0:
    expire_time: str

schema EventExpirationOneOf1:
    expire_after: str


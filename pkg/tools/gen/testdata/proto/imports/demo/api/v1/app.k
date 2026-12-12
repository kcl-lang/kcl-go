schema App:
    r"""
    App

    Attributes
    ----------
    metadata : ObjectMeta, required
        ObjectMeta is declared in demo/common/v1/meta.proto, which
        resources.proto imports publicly.
    phase : "PHASE_UNSPECIFIED" | "PHASE_RUNNING" | "PHASE_STOPPED", required
        Relative to the enclosing package demo.
    containers : [Container], required
        Declared in resources.proto, in the same package.
    resources_by_name : {str:Resources}, required
    owner : AppOwnerOneOf0 | AppOwnerOneOf1, required
    conditions : [Condition], required
    """

    metadata: ObjectMeta
    phase: "PHASE_UNSPECIFIED" | "PHASE_RUNNING" | "PHASE_STOPPED"
    containers: [Container]
    resources_by_name: {str:Resources}
    owner: AppOwnerOneOf0 | AppOwnerOneOf1
    conditions: [Condition]

schema Condition:
    r"""
    Unlike demo.common.v1.Condition, which no field refers to.

    Attributes
    ----------
    type : str, required
    ready : bool, required
    """

    $type: str
    ready: bool

schema ObjectMeta:
    name: str
    labels: Labels
    create_time: str
    owners: [ObjectMeta_OwnerReference]

type Phase = "PHASE_UNSPECIFIED" | "PHASE_RUNNING" | "PHASE_STOPPED"
schema Container:
    image: str
    resources: Resources
    phase: "PHASE_UNSPECIFIED" | "PHASE_RUNNING" | "PHASE_STOPPED"

schema Resources:
    cpu: str
    memory: str

schema ObjectMeta_OwnerReference:
    kind: str
    name: str

schema Labels:
    values: {str:str}

schema AppOwnerOneOf0:
    owner_ref: ObjectMeta_OwnerReference

schema AppOwnerOneOf1:
    owner_name: str


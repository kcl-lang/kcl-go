schema Deployment:
    name: str
    containers: [Deployment_Container]
    strategy?: Strategy
    source: DeploymentSourceOneOf0 | DeploymentSourceOneOf1
    metadata: any
    service_port: Port

schema Deployment_Container:
    image: str
    pull_policy: "ALWAYS" | "IF_NOT_PRESENT" | "NEVER"
    ports: [Deployment_Container_Port]
    env: {str:EnvVar}

type Deployment_Container_PullPolicy = "ALWAYS" | "IF_NOT_PRESENT" | "NEVER"
schema Deployment_Container_Port:
    container_port: int
    protocol: str

schema Strategy:
    kind: "ROLLING_UPDATE" | "RECREATE"
    default_pull_policy: "ALWAYS" | "IF_NOT_PRESENT" | "NEVER"

type Strategy_Kind = "ROLLING_UPDATE" | "RECREATE"
schema EnvVar:
    value: str

schema Port:
    name: str
    number: int

schema DeploymentSourceOneOf0:
    template: Deployment_Container

schema DeploymentSourceOneOf1:
    template_ref: str


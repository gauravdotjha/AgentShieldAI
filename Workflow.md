```mermaid
sequenceDiagram
    participant User
    participant Chatbot
    participant MCPS as Model Context Protocol Server
    participant Agent1 as Data Lineage Agent
    participant Agent2 as Risk Scoring Agent
    participant CyberLayer as Cyberresilience Engine

    User->>Chatbot: Query data risk or lineage info
    Chatbot->>MCPS: Request federated context resolution
    MCPS->>Agent1: Retrieve data lineage and metadata
    Agent1-->>MCPS: Return lineage graph
    MCPS->>Agent2: Compute governance and risk score
    Agent2-->>MCPS: Return scored insights
    MCPS->>CyberLayer: Validate for anomaly or intrusion risk
    CyberLayer-->>MCPS: Return threat score
    MCPS-->>Chatbot: Aggregate insights with provenance and confidence
    Chatbot-->>User: Present insights and Governance Score

```

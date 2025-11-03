```mermaid
graph TD

A1[Databases and NoSQL]
A2[Data Lakes]
A3[SaaS APIs and Cloud Services]
B[Data Ingestion and Metadata Collector]
C1[Lineage Agent]
C2[Cyber Agent]
C3[Governance Agent]
D[Model Context Protocol Server - MCPS]
E[Governance Intelligence Engine]
F[Policy and Classifier Framework]
G[Cyber Resilience Layer]
H[Unified Governance Score Meter]
I[Chatbot and Dashboard - Federated RAG]
J[End Users and Compliance Officers]

A1 --> B
A2 --> B
A3 --> B
B --> C1
B --> C2
B --> C3
C1 --> D
C2 --> D
C3 --> D
D --> E
E --> F
F --> G
G --> H
H --> I
I --> J

classDef data fill:#b3d9ff,stroke:#004080,color:#000;
classDef agent fill:#fff4b3,stroke:#b38600,color:#000;
classDef mcps fill:#ffcccc,stroke:#990000,color:#000;
classDef governance fill:#c6f6d5,stroke:#2f855a,color:#000;
classDef cyber fill:#f8d7da,stroke:#721c24,color:#000;
classDef ui fill:#d6ccff,stroke:#3d1a80,color:#000;

class A1,A2,A3,B data;
class C1,C2,C3 agent;
class D mcps;
class E,F,H governance;
class G cyber;
class I,J ui;

```

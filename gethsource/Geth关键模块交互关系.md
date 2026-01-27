# Geth关键模块交互关系


```plantuml

@startuml
title Geth关键模块交互关系

skinparam component {
  BackgroundColor #F9F9F9
  BorderColor #333
  ArrowColor #555
  FontSize 13
}

' 不使用包，直接绘制分层
rectangle "轻客户端" as Client #lightgray

rectangle "P2P网络层" as P2PLayer #C5DCE8 {
  component "LES协议" as LES
}

rectangle "区块链协议层" as ProtocolLayer #D5E8D5 {
  component "core/types" as CoreTypes
}

rectangle "状态存储层" as StorageLayer #FFF2CC {
  component "trie" as Trie
}

' 连接关系
Client --> LES : "连接"
LES --> CoreTypes : "查询数据"
CoreTypes --> Trie : "读取状态根"
Trie --> LES : "返回证明"

@enduml
```
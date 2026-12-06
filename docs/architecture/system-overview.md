# System Architecture

```mermaid
flowchart TB
    Client["API Client"]
    Gateway["API Gateway"]

    subgraph Core["Marketplace Services"]
        Identity["Identity Service"]
        Seller["Seller Service"]
        Catalog["Catalog Service"]
        Cart["Cart Service"]
        Order["Order Service"]
        Inventory["Inventory Service"]
        Payment["Payment Service"]
        Ledger["Ledger Service"]
        Shipping["Shipping Service"]
        Notification["Notification Service"]
    end

    subgraph Messaging["Asynchronous Messaging"]
        Kafka[("Apache Kafka")]
    end

    subgraph Databases["Database per Service"]
        DB1[("Identity DB")]
        DB2[("Seller DB")]
        DB3[("Catalog DB")]
        DB4[("Cart DB")]
        DB5[("Order DB")]
        DB6[("Inventory DB")]
        DB7[("Payment DB")]
        DB8[("Ledger DB")]
        DB9[("Shipping DB")]
        DB10[("Notification DB")]
    end

    Provider["Payment Simulator / External Provider"]
    Mail["Email Provider"]

    Client --> Gateway

    Gateway --> Identity
    Gateway --> Seller
    Gateway --> Catalog
    Gateway --> Cart
    Gateway --> Order

    Identity --- DB1
    Seller --- DB2
    Catalog --- DB3
    Cart --- DB4
    Order --- DB5
    Inventory --- DB6
    Payment --- DB7
    Ledger --- DB8
    Shipping --- DB9
    Notification --- DB10

    Order <--> |"gRPC: sync calls"| Inventory
    Order <--> |"gRPC: sync calls"| Payment

    Identity <--> |"events / commands"| Kafka
    Seller <--> Kafka
    Catalog <--> Kafka
    Cart <--> Kafka
    Order <--> Kafka
    Inventory <--> Kafka
    Payment <--> Kafka
    Ledger <--> Kafka
    Shipping <--> Kafka
    Notification <--> Kafka

    Payment <--> Provider
    Notification --> Mail
```

## 1. Project Overview

E-Commerce Marketpalce Platform where sellers can provide with their products and customers can easily find and order produscts that interesting for them.

## 2. Architecture Style

Client send requset to API Gateway that provide api to all application functions

API Gateway communicate with each service throw gRPC or assyncronnious messages



## 3. Core Services

Identity Service - to registrate new users and store their data

Seller Service - to manupulate shops and seller identity

Catalog Service - to overvie products tha available in market

Inventory Service - control amount fo each product at storage

Cart Service - to may user choose prodyts that interesting for him, before creating order

Order Service - to manipulati of lifecycle of order from creating to compeletence (or failure)

Payment Service - to provide payment operations for orders

Ledger Service - to store all records of finansial operations

Shipping Service - to provide delivery services for customers 

Notification Service - to provide users with needed notifications of any completed operation


## 4. Data Ownership

Use patter database per service, where every system service own his database with it struct and data

## 5. Communication Patterns

Use Rest API to communicate throw API Gateway and client

To syncronnious communication throw services impelent gRPC communacation way
To assyncronnious communication used message broker with event and commands traking

## 6. Infrastructure

**Apache Kafka** used as message broker

**PostgreSQL** as main DB for project

**gRPC** for synhronnious throw-servoces communication

## 7. Critical Business Flows

Users can registered into application

They can bacome sellers and contribute their products

Customers can order interesting for them products and pay for them and order deliviry

System can store all financial operations and calculate from them satistics

## 8. Reliability and Fault Tolerance

To manipulati Order lifecycle used Saga Transaction pattern

To proccess re-delivered messages used Inbox pattern

To proccess lost messages used Outbox pattern
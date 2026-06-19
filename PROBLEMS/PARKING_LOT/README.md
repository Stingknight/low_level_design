🎯 Problem Statement

Design an extensible parking lot system that supports multiple levels, multiple vehicle types, and dynamic parking spot allocation.

✅ Features Implemented

Multiple parking levels

Different vehicle types

Car

Motorcycle

Truck

Spot allocation based on vehicle type

Singleton ParkingLot manager

Parking and unparking flows

Availability display

🧩 Design Principles Used

Single Responsibility Principle

Open / Closed Principle

Interface Segregation

Composition over Inheritance

Singleton pattern (ParkingLot instance)

🧭 High-Level Architecture

ParkingLot → entry point (singleton)

Level → group of parking spots

ParkingSpot → holds actual vehicles

Vehicle → interface for different vehicle types
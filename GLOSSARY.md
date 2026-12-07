# ECHONET Lite Glossary

This glossary defines terms used in the ECHONET Lite Specification Version 1.14.

<!-- Scope policy: Do not include information about individual device classes, including class names, codes, properties, and examples. -->

## Device

Equipment or a controller that participates in an ECHONET Lite network as a node. A device can expose multiple device object instances.

## Node

A communication endpoint that conforms to the ECHONET Lite specification. Object instances are identified by EOJ within the scope of the node.

## Object

A protocol model that represents equipment functions or node information as properties accessible through ECHONET Lite services.

## Device Object

An object whose properties represent equipment functions available for monitoring or control.

## Profile Object

An object whose properties represent node-level information, such as node status or the list of object instances implemented by the node.

## Class

A type of object defined by its properties and their access rules. A class is identified by the pair `X1.X2`, where `X1` is the class group code and `X2` is the class code within that group.

## Class Group

A category of object classes identified by a one-byte class group code (`X1`), the first byte of the EOJ.

## Instance

An individual object of a given class on a node. The instance code (`X3`) distinguishes objects of the same class on that node.

## EOJ (ECHONET Object Code)

A three-byte code that specifies an object by class group, class, and instance within a node, in that order (`X1.X2.X3`). An instance code of `0x00` designates all instances of the specified class. A Format 1 frame carries the source EOJ (`SEOJ`) and the destination EOJ (`DEOJ`).

## Property

An object attribute with a defined meaning, value encoding, and access rules. A property can represent a status, a measurement, or a setting.

## EPC (ECHONET Property Code)

A one-byte code that identifies a property within the class of the addressed object. The same code can identify different properties in different classes.

## EDT (ECHONET Property Value Data)

A variable-length field that carries a property's value in the encoding specified by its definition. The Property Data Counter (`PDC`) specifies the length of the field in bytes.

## ESV (ECHONET Lite Service Code)

A one-byte code that identifies the service conveyed by a message, such as a property read or write request, a response, or a property value notification.

## Property Map

A property whose value identifies the EPCs that an object instance supports for a given operation. Separate maps cover reading, writing, and announcing status changes.

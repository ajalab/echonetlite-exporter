# ECHONET Lite Glossary

This glossary defines terms used in the ECHONET Lite Specification Version 1.14 and the Machine Readable Appendix (MRA), as well as project-specific shorthand.

<!-- Scope policy: Do not include information about individual classes, including class names, codes, properties, and examples. -->

## Device

Equipment or a controller that participates in an ECHONET Lite network as a node. A device can expose multiple device instances.

## Node

A communication endpoint that conforms to the ECHONET Lite specification. Object instances are identified by EOJ within the scope of the node.

## Object

A protocol model that represents equipment functions or node information as properties accessible through ECHONET Lite services.

## Device Object

An object whose properties represent equipment functions available for monitoring or control.

## Profile Object

An object whose properties represent node-level information, such as node status or the list of object instances implemented by the node.

## Class

A type of object defined by its properties and their access rules. The specification denotes a class by `[X1.X2]`, the combination of its class group code and class code. The dot is a separator in the notation. The EOJ carries `X1` and `X2` as consecutive bytes.

## Class Group

A category of classes.

## Class Group Code

The one-byte code (`X1`) that identifies a class group. It is the first byte of the EOJ.

## Class Code

The one-byte code (`X2`) that identifies a class within its class group. It is the second byte of the EOJ.

## Class Name (`className`)

The name listed alongside a class code in the specification's class code tables. The MRA `className` field gives the name in Japanese (`ja`) and English (`en`).

## Short Name (`shortName`)

The MRA field that gives a class or property a concise, machine-readable name.

## Instance

An individual object of a given class on a node. The instance code (`X3`) distinguishes objects of the same class on that node.

## Device Instance

Project shorthand for an instance of a device object.

## Node Profile Instance

Project shorthand for an instance of a node profile object.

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

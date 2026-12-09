# ECHONET Lite Glossary

This glossary defines terms used in the ECHONET Lite Specification Version 1.14 and the Machine Readable Appendix (MRA), as well as project-specific shorthand.

<!-- Scope policy: Do not include information about individual classes, including class names, codes, properties, and examples. -->

## Device

A _device_ is equipment or a controller that participates in an ECHONET Lite network as a node. A device can expose multiple device instances.

## Node

A _node_ is a communication endpoint that conforms to the ECHONET Lite specification. Object instances are identified by EOJ within the scope of the node.

## Object

An _object_ is a protocol model that represents equipment functions or node information as properties accessible through ECHONET Lite services.

## Device Object

A _device object_ is an object whose properties represent equipment functions available for monitoring or control.

## Profile Object

A _profile object_ is an object whose properties represent node-level information, such as node status or the list of object instances implemented by the node.

## Class

A _class_ is a type of object defined by its properties and their access rules. The specification denotes a class by `[X1.X2]`, the combination of its class group code and class code. The dot is a separator in the notation. The EOJ carries `X1` and `X2` as consecutive bytes.

## Class Group

A _class group_ is a category of classes.

## Class Group Code

A _class group code_ is the one-byte code (`X1`) that identifies a class group. It is the first byte of the EOJ.

## Class Code

A _class code_ is the one-byte code (`X2`) that identifies a class within its class group. It is the second byte of the EOJ.

## Class Name (`className`)

A _class name_ is the name listed alongside a class code in the specification's class code tables. The MRA `className` field gives the name in Japanese (`ja`) and English (`en`).

## Short Name (`shortName`)

A _short name_ is the MRA field that gives a class or property a concise, machine-readable name.

## Instance

An _instance_ is an individual object of a given class on a node. The instance code (`X3`) distinguishes objects of the same class on that node.

## Device Instance

A _device instance_ is the project's shorthand for an instance of a device object.

## Node Profile Instance

A _node profile instance_ is the project's shorthand for an instance of a node profile object.

## EOJ (ECHONET Object Code)

An _EOJ_ is a three-byte code that specifies an object by class group, class, and instance within a node, in that order (`X1.X2.X3`). An instance code of `0x00` designates all instances of the specified class. A Format 1 frame carries the source EOJ (`SEOJ`) and the destination EOJ (`DEOJ`).

## Property

A _property_ is an object attribute with a defined meaning, value encoding, and access rules. A property can represent a status, a measurement, or a setting.

## EPC (ECHONET Property Code)

An _EPC_ is a one-byte code that identifies a property within the class of the addressed object. The same code can identify different properties in different classes.

## EDT (ECHONET Property Value Data)

An _EDT_ is a variable-length field that carries a property's value in the encoding specified by its definition. The Property Data Counter (`PDC`) specifies the length of the field in bytes.

## ESV (ECHONET Lite Service Code)

An _ESV_ is a one-byte code that identifies the service conveyed by a message, such as a property read or write request, a response, or a property value notification.

## Property Map

A _property map_ is a property whose value identifies the EPCs that an object instance supports for a given operation. Separate maps cover reading, writing, and announcing status changes.

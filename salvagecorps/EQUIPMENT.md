# Ship equipment and repair

- **Every hull carries the same essential capabilities.** The light shuttle can fit three fabrication heads on one bench, an autodoc under a folding berth, one drone in a charging drawer, and one engine outside the pressure hull. A hauler can have separate fabrication stations, a drone bay and engines in two nacelles. A wreck may arrive with any of these parts damaged or stripped. This is the design baseline for future interiors. The [playable level](README.md#playing-the-draft) already exercises the recycler pump and membrane repair.
- **Read each entry as a repair decision.** A dirty, bent, loose or seized part may respond to cleaning, straightening, reseating or rebuilding. A shattered or missing part needs a replacement. **Cut** means a sheet part made on the laser cutter, **print** means a shaped part from the 3D printer, **mill** means a precision part from stock on the CNC machine, and **salvage** means finding a compatible part elsewhere. The suggested parts and recipes below are a first design pass.

## Essential ship systems

- **Water recycler.** Takes dirty water from the crater or used water from the cabin and supplies clean water to the tank, parts washer or habitat hose.

  - **Intake and strainer.** Clear the screen, cut a replacement screen from perforated sheet, or print an intake basket. A clogged intake gives a trickle. A missing intake stops pond collection. Cabin return water can still feed the machine.
  - **Pump.** Free a seized shaft, rewind a salvageable motor, or mill a replacement impeller. Burned motor electronics require a salvaged driver. With the pump out, the clean tank can still dispense its stored water.
  - **Membrane cassette.** Print its retaining frame and reseat the seal. A split membrane sends water back to the dirty tank. The membrane medium must come from a compatible donor, such as a passenger utility deck. A fresh frame holds the original fault just as securely.
  - **Outlet valve and manifold.** Mill a valve stem or print a hose coupling. A broken pond branch prevents environmental filtration. Closing that branch leaves the clean tank and washer usable.
  - **Local panel, network port and machine controller.** These are three different parts. If the panel is smashed, a connected bridge panel can run the recycler, or an AI core can supervise a water job. If its last active control route disappears, the pump idles and the outlet shuts. Power and stored clean water remain available. A destroyed machine controller stops the recycler through every route. See [control paths](#what-happens-when-the-water-panel-breaks).

- **Air recycler.** Circulates and refreshes air in occupied, sealed compartments. A shuttle serves one cabin. A large hull can restore one habitable zone at a time.

  - **Blower and ducts.** Clean the fan, print a duct elbow, or mill a new shaft. A blocked branch cuts circulation to the room it serves. A failed blower stops circulation throughout its zone.
  - **Scrubber cartridge.** Cut the outer case and salvage the active insert. With a spent insert the fan still moves air, but the affected zone cannot support extended sealed occupancy.
  - **Air sensor and isolation damper.** Salvage the sensing element or cut and refit the damper blade. Unknown air quality keeps the zone marked unverified. A jammed-open damper prevents isolating that branch until repaired.

- **Electrical supply and distribution.** Starts equipment and allocates available power between life support, the workshop and propulsion.

  - **Generator and regulator.** Rewind recoverable windings, mill a coupling, or salvage the regulator electronics. Loss of generation leaves only stored power and any connected external supply.
  - **Battery rack and cells.** Cut the rack and salvage compatible cells. Failed cells reduce reserve capacity. A working generator can still supply a steady load.
  - **Bus, breakers and branch leads.** Cut bus strips, splice a sound cable or salvage a breaker. An isolated fault can darken the workshop while the air circuit keeps running. A broken main bus leaves even intact machines without supply.

- **Heat rejection.** Carries heat from working machinery to an exterior radiator. It determines which equipment can run together for a sustained job.

  - **Coolant pump and lines.** Rebuild the pump or mill a coupling. A leak takes its loop out of service. Loads on a separate loop remain available.
  - **Radiator and temperature sensor.** Straighten fins or cut replacement fins. Salvage the sensor. Lost radiator area limits sustained output. A missing sensor holds the affected heavy machine idle until it can verify cooling.

- **Propulsion.** Every ship has at least one engine. Each usable engine contributes thrust. Flight also depends on the hull’s load and which directions its remaining engines can control.

  - **Engine mount and alignment carriage.** Cut mounting plates and mill the locating pins. A cracked mount keeps that engine offline even when it passes its bench test.
  - **Feed assembly and drive unit.** Rebuild a feed pump or mill its impeller. A ruined drive core is a wreck find. Losing the only engine grounds a shuttle. A twin-engine hauler may still reposition at low load but lack the thrust or control to depart with cargo.
  - **Steering actuator and feedback sensor.** Mill the joint or salvage the position encoder. An engine stuck at a known angle may still push straight. An engine whose direction cannot be verified stays isolated.

- **Bridge, controls and ship network.** Connects people and machines. The bridge brings navigation, hull condition and equipment control together.

  - **Local or remote interface panel.** Cut a faceplate, print switch caps, or salvage a display and input board. Losing a panel removes that operating position. A sound panel connected elsewhere can take its place.
  - **Machine controller.** Salvage a compatible controller board and fit it in a printed enclosure. This board operates the machine’s drives and interlocks. A networked panel or AI can issue commands only while that board works.
  - **Network port, cable and switch.** Repair a lead or salvage a transceiver or switch. A severed cable disconnects the machines beyond it. Their working local panels can take control directly.
  - **Navigation receiver and maneuvering console.** Salvage the receiver and repair the console controls. Losing a navigation fix can prevent departure while leaving dockside work and local equipment control available.

- **AI core and drone dock.** The core assigns jobs such as maintaining a water reserve, moving bins, or sending a drone to inspect a distant intake. The dock provides a place to charge and exchange tools.

  - **Compute module and memory.** Salvage both. A dead core releases its supervised jobs. A person at a functioning panel can take over a machine, and manually operated workshop tools remain useful.
  - **Core power, cooling and network link.** Refit the power lead, print a fan duct, or replace the network transceiver from salvage. An isolated but healthy core can run jobs on its own connected segment. It cannot dispatch work across the break.
  - **Dock cradle and charging contacts.** Cut a rail, print a cradle and mill the contact mounts. Salvage the charge controller. A damaged dock can strand a healthy drone once its battery is spent.

- **Service drone.** Every hull has provision for at least one. It can inspect a cramped nacelle, carry a part, or operate a tool while the player works elsewhere.

  - **Frame, joints and drive.** Print the frame and gripper fingers, cut link plates and mill shafts. Salvage motors and bearings as needed. A damaged gripper leaves a mobile inspection drone. A seized drive leaves a working camera at the dock.
  - **Battery, camera and radio.** Salvage cells, optics and radio electronics. A blinded drone can still haul along a known route if positioning works. Loss of its command link parks it safely. Restoring the radio gives the core access to the same drone again.

- **Medical autodoc.** Diagnoses and treats injuries aboard every class. The shuttle can use a fold-out berth. A clinic can have several treatment stations sharing stores.

  - **Berth, positioning arm and tool mount.** Cut berth rails, print supports and mill the arm joints. A damaged arm limits the station to examination until it can position a treatment tool.
  - **Scanner, treatment head and medical supply cartridge.** Salvage the calibrated modules and compatible supplies. A working scanner can identify an injury while the player searches for a treatment head. Restoring the head makes that diagnosis actionable.
  - **Clean-water connection and sterile delivery line.** Print a coupling and salvage the sterile insert. A broken line holds treatments requiring clean delivery. The display can still show the patient’s condition.

- **Hull access and pressure boundary.** Lets people, cargo and drones move between the yard and the parts of the ship that can support them.

  - **Hatch leaf, hinges and manual release.** Cut a patch or mill a hinge pin. A seized drive can yield to a working hand release. A buckled frame can still prevent an intact recycler or occupied stretcher from fitting through.
  - **Pressure seal and latch sensor.** Salvage the appropriate seal and sensor. A door may open and close on the ground while still failing its pressure test. Isolating that compartment lets other sealed spaces return to use.

## The three fabrication tools

- **3D printer.** Turns suitable feedstock into shaped pieces, including duct elbows, bin dividers, cable clips, drone frames and gripper fingers.

  - **Feed drive and deposition head.** Clean a jam, mill a feed gear or salvage a compatible heater and sensor. A damaged feed drive can skip material and spoil the part. A destroyed head prevents printing.
  - **Bed, carriage and axis drive.** Cut a bed plate, print a carriage bracket on another printer, or mill a guide block. A shortened working axis can still print a small fitting while a one-piece drone frame is too large.

- **Laser cutter.** Cuts flat stock for belt sidewalls, inserter links, container panels, recycler screens, wagon beds and repair plates.

  - **Emitter and optics.** Clean and align sound optics. A cracked lens or burned emitter must be salvaged. A weak emitter can still cut thin sheet, leaving thicker jobs queued.
  - **Gantry, guides and work supports.** Mill a pulley or cut replacement slats. A bent guide spoils long straight cuts. Small jobs within the undamaged area can continue.

- **CNC machine.** Mills accurate mating surfaces and load-bearing pieces such as shafts, rollers, valve seats, axle blocks and robot joints.

  - **Spindle, bearings and cutting tool.** Reseat the spindle or salvage precision bearings and hardened cutters. Excess play rules out a close-fitting pump shaft before it rules out a rough support bracket.
  - **Workholding and axis motion.** Mill replacement jaws on another machine, cut a fixture plate or salvage a drive encoder. A failed clamp prevents securing the job. A damaged axis limits the shapes the mill can reach.

## What the workshop can build

- **Belts and inserters** move material between stations.

  - A belt uses cut sidewalls, milled rollers, a salvaged motor and a usable belt loop. A seized roller backs up that lane.
  - An inserter uses cut links, a printed gripper, milled pivots and a salvaged actuator. Broken fingers lose the pickup. A failed pivot stops transfer even if the belt still runs.

- **Scrap recyclers and containers** separate mixed scrap and hold sorted outputs.

  - A scrap recycler uses a cut hopper and sorting screen, printable chutes, milled shafts and a drive motor. A torn screen mixes two output grades. A broken drive stops feeding both. This machine processes solids; the water recycler serves the fluid loop.
  - A container uses cut wall panels, printed dividers and a milled latch. A broken divider mixes loose parts. A damaged latch still permits stationary storage but makes the bin unsuitable for hauling.

- **Wagons, drone frames and robot assemblies** turn the same workshop into a vehicle shop.

  - A wagon uses a cut bed, milled axles, wheels and a coupling. A broken coupling leaves a useful stationary platform. Replacing it puts the wagon back on the tug.
  - A printed drone frame can take interchangeable cut links and milled joints. Recovered motors, cells and control electronics turn the assembly into a working machine. A player can build and stock spare frames well before finding a second flight controller.

## What happens when the water panel breaks?

- **A healthy recycler needs water, power, a working pump and membrane, a machine controller, and one active way to operate it.** There are three control paths in this example.

  - **Local operation.** The panel on the machine talks directly to its controller. A break in the ship network leaves this path usable.
  - **Remote manual operation.** Another functioning panel reaches the recycler through a live network path. The player can run a normal flush from the bridge while the local panel is destroyed. The AI core can be offline for this route.
  - **Supervised operation.** A functioning AI core on the same reachable network runs the filtration job. Both human-facing displays can be dark. Losing the core pauses the job unless the player takes over at a surviving panel. Losing the recycler’s network port cuts off both remote paths. With its local panel already destroyed, it stops. The outlet closes and clean water already in storage stays clean.

- **A testable repair choice.** The player on the bridge sees the inspection glass drain during a flush. That observation points to a fluid fault even though the bridge successfully issued the command. If instead the bridge loses contact and someone at the local panel can complete the flush, the next trip is for a lead or a transceiver. The same ship can need either repair, and the player has a way to tell which expedition is worth making.

- **The first working tool can come from outside.** Hand cleaning, rewinding, swapping a donor module, and borrowing a working machine aboard another wreck give a stranded player ways to restore the first fabrication station. A ruined printer never requires the player to print its only possible replacement on that same printer.

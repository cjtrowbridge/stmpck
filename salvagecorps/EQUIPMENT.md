# Ship equipment and repair

Every carryable part gets a name that tells the player what it is. The passenger wreck contains a **water filter** marked “membrane cassette”. The player checks the condition of the whole filter, carries it home and fits it into the water recycler.

This is the equipment catalogue for the current ship design. Every hull contains the common machines, including the three fabrication tools. Wreck damage appears on their installed components. A shuttle can share a tool gantry and fold its autodoc into a bunk. A hauler can give each tool its own station and fit an engine in each nacelle. The [hull layouts](ROADMAP.md#what-a-hulls-shape-lets-you-do) give those choices a physical setting. The [playable draft](README.md#playing-the-draft) currently exercises the water pump and filter recovery.

In the list below, **cut** means laser-cut from sheet, **print** means 3D-print from feedstock, **mill** means machine from solid stock on the CNC mill, and **salvage** means recover a compatible finished part. Each machine lists its components. Each named component has one condition and is the smallest item the player can diagnose, repair, fabricate or replace. Each entry names one item. Repeated parts, such as wheels, use the same name at every mounting point.

## Common equipment on every ship

- **Water recycler** turns dirty crater or cabin water into clean water for drinking, washing and pond restoration.

  - **Water intake hose** draws from the crater. Patch a puncture or salvage a replacement hose. A leak starves the pond intake. The cabin return can still supply the purifier.
  - **Debris filter** catches grit before the pump. Clean the screen or cut a new one from perforated sheet. A clog reduces flow even with a good pump.
  - **Water pump motor** drives the pump. Rewind its coils or salvage a motor. With the motor stopped, stored clean water remains available.
  - **Water pump impeller** pushes water through the filter. Free a seized impeller or mill a replacement. A motor that spins without moving water points to this part.
  - **Water filter** separates contaminants from the water. Rinse a clogged filter to restore flow. A torn filter fails the flush and sends water back to the dirty tank. Salvage a compatible water filter from a passenger wreck and swap it in.
  - **Clean-water tank** stores the output. Patch the shell with cut plate. A leaking tank loses its reserve even when the purifier passes a flush test.
  - **Water distribution valve** directs clean water to a chosen branch. Free a stuck valve or salvage a replacement valve. A broken pond outlet can be isolated while the washer and tank stay usable.
  - **Inspection glass** shows whether clean water holds after a flush. Salvage a clear window. A clouded window hides that diagnostic cue even if the purifier works.
  - **Control panel** starts a local flush. A broken panel leaves bridge and AI control available over the network.

- **Air recycler** keeps occupied, sealed compartments habitable.

  - **Ventilation fan** moves air through the purifier. Clean a fouled fan or salvage a working fan. A stopped fan takes its whole air zone out of service.
  - **Air filter** removes carbon dioxide from circulating air. Salvage a fresh cartridge when this one is spent. A spent cartridge leaves air moving but limits sealed occupancy.
  - **Oxygen tank** stores breathable oxygen. Salvage a charged tank when the reserve runs out.
  - **Pressure regulator** meters oxygen into the cabin. Salvage a regulator if a full tank cannot supply the cabin at a safe pressure.
  - **Air duct** carries air into one room. Clear a blockage or print a replacement duct to restore airflow.
  - **Shutoff flap** isolates a leaking room. Free a jammed flap or cut a replacement.
  - **Air-quality sensor** checks the compartment atmosphere. Salvage a calibrated sensor. The fan can run with a failed sensor, but the bridge cannot verify the room is safe.

- **Electrical generator** supplies continuous power.

  - **Generator winding** produces current. Rewind recoverable coils or salvage a replacement winding. A failed generator leaves the ship dependent on batteries or external power.
  - **Generator shaft coupling** transfers rotation. Mill the coupling. A sheared coupling lets the drive spin while the generator produces nothing.
  - **Voltage regulator board** stabilizes the output. Salvage a compatible board. Unstable output disconnects the generator from sensitive equipment.

- **Battery bank** stores reserve power.

  - **Battery cell** stores reserve power. Salvage a cell to regain running time.
  - **Battery rack** secures the cells. Cut a replacement rack to bring loose cells back into service.

- **Power distribution board** routes power to individual machines.

  - **Power bar** carries the main supply. Cut a replacement conductive strip. A break disconnects everything downstream.
  - **Circuit breaker** protects one circuit. Salvage a breaker to reconnect its branch safely.
  - **Power cable** feeds one branch. Splice a break to restore power there. Other branches can keep running.
  - **External power socket** accepts a cable from a neighboring wreck. Clean the socket or salvage a compatible one. A destroyed socket cuts off borrowed power even if the internal wiring is sound.

- **Cooling system** carries machine heat to an exterior radiator.

  - **Coolant pump** circulates coolant. Free or salvage the pump if heavy machines overheat under load.
  - **Coolant pipe** carries coolant to the radiator. Patch a leak before refilling the loop.
  - **Heat radiator** releases heat outside. Straighten bent fins or salvage a radiator. Lost radiator area reduces the sustained load the ship can run.
  - **Temperature sensor** reports overheating. Salvage a sensor. Its machine stays at idle when safe cooling cannot be verified.

- **Propulsion engine** provides thrust. Every hull needs at least one. Larger ships may need several healthy engines to lift a full load.

  - **Engine mount** holds the engine in alignment. Straighten it or cut a replacement. A loose engine stays offline even if it runs on the test stand.
  - **Propellant tank** stores the engine’s working fluid. Patch a leak or salvage a tank to hold enough for departure.
  - **Feed pump** delivers propellant to the engine. Free a seized pump or salvage one. A failed pump leaves the engine without thrust even with a full tank.
  - **Drive core** converts the engine’s supply into thrust. Salvage a compatible core if it is destroyed. A one-engine shuttle is grounded. A hauler with a second working engine may still reposition unloaded.
  - **Steering motor** aims the engine. Repair or salvage the motor. An engine stuck at a known angle can still give limited thrust.
  - **Angle sensor** reports the engine’s direction. Salvage the sensor if the angle is unknown and the engine stays isolated.

- **Airlock** admits cargo or people and seals occupied rooms.

  - **Hatch door** closes the opening. Patch a puncture with cut plate before pressurizing the room.
  - **Hatch frame** sets the clearance for cargo. Straighten a buckled frame to get a stretcher or water filter through.
  - **Hatch hinge** lets the door swing. Free or salvage a hinge if the door binds.
  - **Door motor** opens the hatch under power. Salvage a replacement to restore powered access.
  - **Release handle** opens the hatch by hand when the motor fails. Mill a replacement handle.
  - **Door seal** holds cabin pressure. Salvage a seal if air escapes around the closed hatch.
  - **Latch sensor** confirms the hatch is shut. Salvage a working sensor to pass the closure check.

- **Bridge navigation console** gives the pilot a fix and control of the working engines.

  - **Navigation antenna** picks up positioning signals. Repair its connection or salvage an antenna if signals disappear.
  - **Navigation receiver** uses those signals to locate the ship. Salvage a receiver to restore route plotting.
  - **Flight control panel** accepts steering and thrust commands. Salvage a working flight panel. A failed panel removes the pilot’s station. A compatible second flight console can take over.

- **Control network** lets people and the ship AI operate equipment from different locations.

  - **Control panel** controls its host machine when mounted locally. Fit the same panel on the bridge to operate any machine reachable from there. Salvage a working panel to restore either station.
  - **Network cable** links a machine to its room switch. Repair or salvage the cable. A break leaves the machine available at its local panel.
  - **Network trunk** carries traffic between switches. Repair or salvage the trunk. A break cuts routes through it while devices on each switch can still communicate locally.
  - **Network switch** connects machines in a room and links them to other switches. Salvage a working switch. A failed switch disconnects everything plugged into it.

- **Ship AI core** schedules filtration, hauling, inspections and other jobs.

  - **CPU** runs the automation software. The drone uses the same removable CPU. Salvage one or borrow one from a parked drone. A dead processor pauses supervised jobs. A player can take over at a working panel.
  - **AI RAM** holds job plans. Salvage compatible memory. Lost working memory prevents the affected routines from running.
  - **AI cryogenic pump** cools the core to keep it online. Repair or salvage a cryogenic pump. An overheated core runs very slowly.

- **Service drone** inspects tight spaces, carries parts and changes tools.

  - **CPU** runs the drone. A drone that lends its CPU to the ship AI stays parked until a replacement is fitted.
  - **Drone frame** carries the equipment. Print the frame or cut reinforcement plates. A cracked chassis reduces payload or grounds the drone.
  - **Drone drive motor** moves the drone. Salvage a motor to restore movement. A stranded drone can still inspect its surroundings.
  - **Robot joint** lets the drive change position. Free or salvage a seized joint to restore its range of motion.
  - **Drone multi-tool arm** picks up cargo and holds tools. Print or mill a replacement arm. A drone with a broken arm can still scout, but it cannot haul or repair equipment.
  - **Drone battery** supplies power. Recharge it at the dock or salvage a replacement. A flat battery stops the drone.

- **Charging dock** recharges a parked drone.

  - **Drone docking cradle** guides the drone home and recharges it. Print or salvage a replacement cradle. When the cradle fails, the drone can finish a trip on its remaining charge.

- **Autodoc** examines and treats injuries.

  - **Display panel** shows local status and accepts commands. A failed display prevents local operation.
  - **Robot arm** positions the treatment tool. Salvage an arm or borrow the same arm from a loading station. A seized arm leaves the scanner available for examination.
  - **Diagnostic scanner** identifies the injury. Salvage a scanner. A robot arm cannot select a treatment for an undiagnosed injury.
  - **Treatment tool** treats a diagnosed injury. Salvage a working tool. The scanner can still examine a patient while the tool is broken.
  - **Medical cartridge** supplies medical consumables. Salvage a fresh cartridge when it runs out. The autodoc also draws clean water from the ship.

## Fabrication machines on every ship

All three fabrication machines use the same removable tool gantry to position their tools. Straighten a bent gantry or salvage a working one from another station. A hull can also mount several tools on a single gantry. Its available travel then limits every tool mounted on it.

- **3D printer** makes shaped pieces such as bins, ducts, drone multi-tool arms and drone body frames.

  - **Material feeder** advances printing stock. Clear a jam or mill a replacement feeder. A slipping feeder leaves gaps in the print.
  - **Print head** deposits material. Clear a clog or mill a replacement head. A blocked head leaves the gantry moving without depositing material.
  - **Print head heater** melts feedstock. Salvage a working heater. A cold head cannot extrude material.
  - **Cooling fan** keeps the feeder cool. Clean or salvage the fan. With a failed fan the printer starts normally, then clogs as the feeder heats up.
  - **Tool gantry** positions the print head. With limited travel the printer can still print a coupling while a drone frame exceeds its reach.

- **Laser cutter** cuts flat components such as bin walls, conveyor rails, robot links and wagon beds.

  - **Laser emitter** produces the beam. Salvage a working emitter. A weak one limits the cutter to thin sheet.
  - **Focusing lens** focuses the beam on the cut. Clean or align the lens if the cut widens. Salvage a replacement if it cracks.
  - **Tool gantry** positions the laser. With limited travel the cutter can still cut a short bracket. A long conveyor rail needs the full stroke.

- **CNC mill** cuts precise shafts, mating surfaces, valve seats and axle blocks from solid stock.

  - **Spindle** holds the cutter steady as it turns. Reseat or salvage a worn spindle. A wobble spoils a precision shaft even if the mill can still rough out a bracket.
  - **Milling bit** cuts the stock. Salvage a sharp bit when a worn one stops cutting cleanly.
  - **Tool gantry** positions the spindle. With limited travel the mill can still machine a small fitting. A long drive axle needs the full stroke.

## Workshop equipment the player can build

- **Electric cargo tug** carries bulky salvage over long distances.

  - **Traction motor** moves the tug. Rewind or salvage a motor if it fails under power.
  - **Drive axle** transmits rotation to the wheels. Mill a replacement. A broken axle strands the load.
  - **Wheel** supports the tug. Salvage a wheel to replace one damaged by an impact.
  - **Wheel bearing** lets a wheel turn freely. Wash a grit-seized bearing or salvage a replacement to restore easy rolling.
  - **Traction battery** powers the tug. Recharge it or salvage a battery. A worn battery shortens the trip.
  - **Motor controller** regulates traction speed. Salvage a controller if the motor stays idle with a charged battery.
  - **Cargo cradle** secures fragile loads. Print a replacement before hauling a water filter. An empty tug can still scout.
  - **Equipment socket** accepts expedition gear. Salvage a socket to fit expedition gear such as a winch.

- **Gravity feeder** sends loose salvage downhill without power. It can keep feeding a bin during a workshop outage.

  - **Feed hopper** collects a batch above the chute. Cut a replacement hopper from sheet. A cracked hopper spills its load, though the player can still feed the chute by hand.
  - **Gravity chute** guides parts downhill. Clear a jam, form a chute from salvaged drawer slides or print a replacement. A blocked chute leaves the batch in the hopper.

- **Powered conveyor** carries salvage along a lane while its drive has power.

  - **Conveyor belt loop** carries the load. Salvage a replacement for a torn loop. The motor can turn while the load stays put.
  - **Conveyor roller** supports the belt. Free a seized roller or mill a replacement. A dragging roller backs up its lane.
  - **Drive motor** turns the belt. Rewind or salvage the motor. A stopped motor leaves the gravity feeder available for downhill work.

- **Loading arm** moves one item between a belt, a machine and a storage bin.

  - **Robot arm** reaches and grips the item. The same arm fits the autodoc. Salvage a replacement or carry the robot arm to the infirmary when someone needs treatment. The player can unload the belt by hand.
  - **Drive motor** powers each lift. Rewind the motor or borrow the conveyor’s drive motor. A failed motor leaves the arm idle while the belt keeps moving.

- **Scrap recycler** separates solid salvage into reusable materials.

  - **Sorting screen** grades scrap by size. Cut a screen to replace a torn one that mixes grades.
  - **Output chute** routes one grade to its bin. Print a chute to restore a lost output stream.
  - **Feed roller** draws scrap into the sorter. Free a seized roller or mill a replacement when scrap piles up at the inlet.
  - **Drive shaft** transmits power to the rollers. Mill a shaft if the motor turns without feeding scrap.
  - **Drive motor** powers the sorter. Rewind or salvage the motor to restart every output.

- **Storage container** buffers material or carries a batch on a wagon.

  - **Bin shell** holds loose parts. Patch it with cut sheet to stop a spill.
  - **Bin divider** separates stored parts by grade. Print a divider to keep two batches apart.
  - **Lid latch** secures the load in transit. Mill a replacement latch. The bin remains useful for stationary storage while the latch is broken.

- **Cargo wagon** carries intact machinery too large to move by hand.

  - **Wagon bed** supports the cargo. Cut a bed to replace one that buckles under load.
  - **Wheel** carries the wagon. Salvage a wheel before towing a loaded wagon.
  - **Wheel bearing** lets a wheel roll freely. Clean or salvage a bearing if the wagon drags.
  - **Axle** supports the wheels. Mill an axle to get a stranded wagon rolling again.
  - **Tow coupling** attaches the tug. Mill a coupling to restore towing.
  - **Cargo cradle** secures fragile cargo. Print a fitted cradle before hauling an intact water filter.

- **Modular robot chassis** takes interchangeable drive, tool and control assemblies. The service drone is one use for the same stock of robot parts.

  - **Robot frame** supports the mechanism. Print a replacement for a cracked frame.
  - **Robot joint** lets the robot change position. Free a seized joint or salvage one from a drone.
  - **Tool bracket** holds an attachment. Cut a replacement so the robot can use its tool again.
  - **Drone drive motor** moves the robot. Salvage a motor from a service drone to restore motion.
  - **Drone battery** powers the robot. Fit a charged drone battery to return it to service.
  - **CPU** runs the robot’s commands. Borrow a processor from a drone or ship AI if the robot cannot start.

## Class equipment and life-path fittings

These fittings distinguish hulls and vocations. A ship can restore its basic life support while its specialist equipment is still damaged.

- **Cloaking device** conceals part of the stealth ship or its expedition tug.

  - **Cloak generator** supplies every active emitter. Salvage a working generator. Its loss takes the entire cloak offline.
  - **Cloak emitter** conceals the area around its mount. Salvage an emitter or move one from another mount. Losing the stern emitter exposes the unloading area while the bow can remain concealed.
  - **Tug emitter socket** accepts a borrowed hull emitter for a concealed expedition. Salvage a compatible socket. A broken socket leaves the tug exposed while emitters aboard the ship retain their coverage.

- **Recon scanner** surveys approaches from the reconnaissance bridge.

  - **Sensor array** picks up nearby movement. Salvage an array if contacts disappear.
  - **Signal processor** resolves contacts. Salvage a processor if the scan display loses its tracks.

- **Survey mast** locates wrecks across the yard.

  - **Survey sensor** locates nearby wrecks. Salvage a sensor to restore remote observation.
  - **Mast hinge** lets the mast extend. Free or mill a hinge to recover full survey range.

- **Sampling station** collects pond water for inspection.

  - **Sample pump** draws water into the station. Repair or salvage the pump to resume sampling.

- **Cargo ramp** gives vehicles access to the cargo deck.

  - **Ramp hinge** lets the ramp lower for vehicles. Free or mill a hinge to restore wheeled access.

- **Overhead crane** moves cargo across a bay.

  - **Crane trolley** carries the load across the bay. Salvage a trolley to restore sideways travel.
  - **Hoist motor** raises the load. Salvage the motor if the trolley travels but cannot lift.

- **Deck lift** carries heavy loads between decks.

  - **Lift rail** guides the platform. Straighten a bent rail to restore access to upper decks.

- **Salvage winch** recovers oversized machines outside a tug.

  - **Winch drum** reels in the load. Free or salvage a seized drum to resume hauling.
  - **Tow cable** reaches a load beyond the winch. Salvage rated cable if it snaps.
  - **Tow fitting** anchors the load to the hull. Mill a fitting before towing from a damaged mount.

- **Perimeter defense station** protects an approach to an armored berth.

  - **Display panel** shows local status and accepts commands. A failed display prevents local operation.
  - **Lookout sensor** spots movement near the berth. Salvage a sensor to restore warnings to the unloading crew.
  - **Control panel** operates the station. Salvage a panel to restore local control.
  - **Powered mount** turns the station toward an approach. Free a stuck mount to cover its blind side.

- **Landing beacon** guides arriving crews to a shared berth.

  - **Beacon lamp** marks the berth for nearby crews. Salvage a lamp if the landing site goes dark.

- **Yard radio** broadcasts the berth coordinates to distant crews.

  - **Radio transmitter** sends the coordinates. Salvage a transmitter to restore the broadcast.
  - **Antenna mast** raises the antenna above the scrap. Repair a bent mast to restore radio range.

- **Parts washer** uses clean water to free grit-seized parts.

  - **Wash basket** holds small parts under the spray. Cut a replacement so loose bearings stay in the washer.
  - **Spray nozzle** directs water over the parts. Clear a blockage or mill a nozzle to resume washing.

- **Habitat irrigation system** uses a separate clean-water outlet for pond restoration.

  - **Habitat hose** carries clean water to the crater inlet. Mend a split hose to resume irrigation while the washer remains available.

## What happens when the water panel breaks?

- **Try the flush at the purifier and at the bridge.** If the local panel is dark and the bridge starts the pump, replace the purifier’s control panel. A person can still run the purifier from the bridge while the AI is offline. With both panels dark, a connected AI core can still run its filtration job.
- **Try another machine on the purifier’s room switch.** If the local flush works and the bridge can reach the other machine alone, inspect the purifier’s network cable. If both machines work locally and neither responds from the bridge, trace their shared route through the room switch and trunk. A core on the purifier’s side of a broken trunk can still supervise it.
- **Lose the last working control route.** With the local panel broken, disconnect the purifier’s cable and the pump idles. The outlet closes and stored water stays clean. Replacing the panel restores local control. Repairing the cable restores any reachable bridge or AI control.
- **Watch the inspection glass.** If the bridge starts the pump and water fills the glass before draining back into the dirty tank, the command got through. Inspect the water filter. A torn filter needs a whole replacement from a compatible wreck.
- **Stranded workshop.** Hand cleaning, rewinding, donor modules and borrowing another wreck’s working tool give the player ways to restore a first fabrication machine. A ruined printer can get a working print head from the yard.

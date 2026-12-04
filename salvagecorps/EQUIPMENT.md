# Ship equipment and repair

Every carryable part gets a name that tells the player what it is. The passenger wreck contains a **water filter (membrane cassette)**. The player checks the condition of the whole filter, carries it home and fits it into the water recycler.

This is the equipment catalogue for the current ship design. Every hull has a place for the common systems, though a wreck may be missing entire machines. A shuttle can share a tool gantry and fold its autodoc into a bunk. A hauler can give each tool its own station and fit an engine in each nacelle. The [hull layouts](ROADMAP.md#what-a-hulls-shape-lets-you-do) give those choices a physical setting. The [playable draft](README.md#playing-the-draft) currently exercises the water pump and filter recovery.

In the list below, **cut** means laser-cut from sheet, **print** means 3D-print from feedstock, **mill** means machine from solid stock on the CNC mill, and **salvage** means recover a compatible finished part. Each machine lists its components. Each named component has one condition and is the smallest item the player can diagnose, repair, fabricate or replace. Components listed together are peers on the same machine.

## Common equipment on every ship

- **Water purifier (water recycler)** turns dirty crater or cabin water into clean water for drinking, washing and pond restoration.

  - **Water intake hose** draws from the crater. Patch a puncture or salvage a replacement hose. A leak starves the pond intake. The cabin return can still supply the purifier.
  - **Debris filter (intake strainer)** catches grit before the pump. Clean the screen or cut a new one from perforated sheet. A clog reduces flow even with a good pump.
  - **Water pump motor** drives the pump. Rewind its coils or salvage a motor. With the motor stopped, stored clean water remains available.
  - **Water pump impeller** pushes water through the filter. Free a seized impeller or mill a replacement. A motor that spins without moving water points to this part.
  - **Water filter (membrane cassette)** separates contaminants from the water. Rinse a clogged filter to restore flow. A torn filter fails the flush and sends water back to the dirty tank. Salvage a compatible water filter from a passenger wreck and swap it in.
  - **Clean-water tank** stores the output. Patch the shell with cut plate. A leaking tank loses its reserve even when the purifier passes a flush test.
  - **Water distribution valve (outlet manifold)** directs clean water to a chosen branch. Free a stuck valve or salvage a replacement valve. A broken pond outlet can be isolated while the washer and tank stay usable.
  - **Water-level window (inspection glass)** shows whether clean water holds after a flush. Salvage a clear window. A clouded window hides that diagnostic cue even if the purifier works.
  - **Control panel** starts a local flush. A broken panel leaves bridge and AI control available over the network.

- **Air purifier (air recycler)** keeps occupied, sealed compartments habitable.

  - **Ventilation fan** moves air through the purifier. Clean a fouled fan or salvage a working fan. A stopped fan takes its whole air zone out of service.
  - **Air filter (carbon-dioxide scrubber cartridge)** removes carbon dioxide from circulating air. Salvage a fresh cartridge when this one is spent. A spent cartridge leaves air moving but limits sealed occupancy.
  - **Oxygen supply tank and pressure regulator** replenish breathable oxygen. Salvage a charged tank or regulator. A working scrubber alone cannot replenish a depleted oxygen supply.
  - **Air duct and shutoff flap (isolation damper)** carry air into one compartment and let the crew seal it off. Print a duct elbow or cut a flap. A blocked branch loses airflow. A flap jammed open prevents isolating a leaking room.
  - **Air-quality sensor** checks the compartment atmosphere. Salvage a calibrated sensor. The fan can run with a failed sensor, but the bridge cannot verify the room is safe.

- **Electrical generator** supplies continuous power.

  - **Generator winding** produces current. Rewind recoverable coils or salvage a replacement winding. A failed generator leaves the ship dependent on batteries or external power.
  - **Generator shaft coupling** transfers rotation. Mill the coupling. A sheared coupling lets the drive spin while the generator produces nothing.
  - **Voltage regulator board** stabilizes the output. Salvage a compatible board. Unstable output disconnects the generator from sensitive equipment.

- **Battery bank and power distribution board** store power and route it to individual machines.

  - **Battery cells and battery rack** hold reserve energy. Salvage cells and cut a replacement rack. Bad cells shorten operating time. A broken rack limits how many good cells can be secured.
  - **Power distribution bar (busbar)** carries the main supply. Cut a replacement conductive strip. A break disconnects everything downstream.
  - **Circuit breaker and branch cable** protect and feed one circuit. Salvage a breaker or splice a sound cable. A disconnected workshop can leave the air recycler running on its own branch.
  - **External power socket** accepts a cable from a neighboring wreck. Clean the socket or salvage a compatible one. A destroyed socket cuts off borrowed power even if the internal wiring is sound.

- **Cooling system** carries machine heat to an exterior radiator.

  - **Coolant pump and coolant pipe** circulate coolant. Rebuild the pump or patch the pipe. A dry or leaking loop forces its heavy machines to idle.
  - **Heat radiator** releases heat outside. Straighten bent fins or salvage a radiator. Lost radiator area reduces the sustained load the ship can run.
  - **Temperature sensor** reports overheating. Salvage a sensor. Its machine stays at idle when safe cooling cannot be verified.

- **Propulsion engine** provides thrust. Every hull needs at least one. Larger ships may need several healthy engines to lift a full load.

  - **Engine mount and alignment pins** secure the engine to the hull. Cut a mount plate or mill new pins. A loose engine stays offline even if it runs on the test stand.
  - **Propellant tank and feed pump** store and deliver the engine’s working fluid. Salvage a compatible tank. Free a seized pump or salvage a working pump. An empty tank or failed pump leaves that engine without thrust.
  - **Thrust generator (drive core)** converts the engine’s supply into thrust. Salvage a compatible core if it is destroyed. A one-engine shuttle is grounded. A hauler with a second working engine may still reposition unloaded.
  - **Engine steering motor and angle sensor** aim the engine and report its direction. Repair the steering motor or salvage the sensor. A known fixed angle permits limited thrust. An unknown angle keeps the engine isolated.

- **Hatch and airlock** admit cargo or people and seal occupied rooms.

  - **Hatch door, frame and hinges** define the actual opening. Cut a door patch, straighten the frame or salvage a hinge. A buckled doorway can pass a person while trapping a loaded stretcher or water filter outside.
  - **Door motor and manual release handle** provide two ways to open the hatch. Salvage the motor or mill a handle. A working handle lets the player board after motor failure.
  - **Airtight door seal and latch sensor** hold pressure and verify closure. Salvage a seal or sensor. A door can close in the yard and still fail its flight pressure check.

- **Bridge navigation console** gives the pilot a fix and control of the working engines.

  - **Navigation receiver and antenna** determine the ship’s position. Salvage the receiver or repair the antenna connection. Losing the fix prevents a plotted departure while dockside work continues.
  - **Flight control panel** accepts steering and thrust commands. Salvage a working flight panel. A failed panel removes the pilot’s station. A compatible second flight console can take over.

- **Machine controls and data network** let people and the ship AI operate equipment from different locations.

  - **Control panel** controls its host machine when mounted locally. Fit the same panel on the bridge to operate any machine reachable from there. Salvage a working panel to restore either station.
  - **Network cable** links a machine to its room switch. Repair or salvage the cable. A break leaves the machine available at its local panel.
  - **Network trunk** carries traffic between switches. Repair or salvage the trunk. A break cuts routes through it while devices on each switch can still communicate locally.
  - **Network switch** connects machines in a room and links them to other switches. Salvage a working switch. A failed switch disconnects everything plugged into it.

- **Computer (ship AI core)** schedules filtration, hauling, inspections and other jobs.

  - **CPU** runs the automation software. The drone uses the same removable CPU. Salvage one or borrow one from a parked drone. A dead processor pauses supervised jobs. A player can take over at a working panel.
  - **AI RAM** holds job plans. Salvage compatible memory. Lost working memory prevents the affected routines from running.
  - **AI cryogenic pump** cools the core to keep it online. Repair or salvage a cryogenic pump. An overheated core runs very slowly.

- **Service drone and charging dock** inspect tight spaces, carry parts and change tools.

  - **CPU** runs the drone. A drone that lends its CPU to the ship AI stays parked until a replacement is fitted.
  - **Drone chassis (body frame)** carries the equipment. Print the frame or cut reinforcement plates. A cracked chassis reduces payload or grounds the drone.
  - **Drone drive motor and joints** move the drone. Salvage a motor or salvage working joints. A seized drive leaves a stationary inspection camera.
  - **Drone multi-tool arm** picks up cargo and holds tools. Print or mill a replacement arm. A drone with a broken arm can still scout, but it cannot haul or repair equipment.
  - **Drone battery** supplies power. Recharge it at the dock or salvage a replacement. A flat battery stops the drone.
  - **Drone docking cradle** guides the drone home and recharges it. Print or salvage a replacement cradle. When the cradle fails, the drone can finish a trip on its remaining charge.

- **Automated medical station (autodoc)** examines and treats injuries.

  - **Robot arm** positions the treatment tool. Salvage an arm or borrow the same arm from a loading station. A seized arm leaves the scanner available for examination.
  - **Diagnostic scanner** identifies the injury. Salvage a scanner. A robot arm cannot select a treatment for an undiagnosed injury.
  - **Medical treatment tool and supply cartridge** deliver the treatment. Salvage the medical tool and compatible consumables. A healthy scanner can still identify an injury while the player searches for either. Clean water in the ship's systems is also needed for medical treatments.

## Fabrication machines on every ship

All three fabrication machines use the same removable tool gantry to position their tools. Straighten a bent gantry or salvage a working one from another station. A hull can also mount several tools on a single gantry. Its available travel then limits every tool mounted on it.

- **3D printer** makes shaped pieces such as bins, ducts, drone multi-tool arms and drone body frames.

  - **Material feeder** advances printing stock. Clear a jam or mill a replacement feeder. A slipping feeder leaves gaps in the print.
  - **Print head** deposits material. Clear a clog or mill a replacement head. A blocked head leaves the gantry moving without depositing material.
  - **Print head heater** melts feedstock. Salvage a working heater. A cold head cannot extrude material.
  - **Cooling fan** keeps the feeder cool. Clean or salvage the fan. With a failed fan the printer starts normally, then clogs as the feeder heats up.
  - **Tool gantry** positions the print head. With limited travel the printer can still print a coupling while a drone frame exceeds its reach.

- **Sheet-metal laser cutter** cuts flat components such as bin walls, conveyor rails, robot links and wagon beds.

  - **Laser emitter and focusing lens** produce and focus the cutting beam. Clean and align intact optics. Salvage a cracked lens or failed emitter. A weak beam limits the machine to thin sheet.
  - **Tool gantry** positions the laser. With limited travel the cutter can still cut a short bracket. A long conveyor rail needs the full stroke.

- **Computer-controlled milling machine (CNC mill)** cuts precise shafts, mating surfaces, valve seats and axle blocks from solid stock.

  - **Tool spindle, spindle bearings and milling bit** hold and turn the cutter. Reseat the spindle or salvage precision bearings and hardened bits. Excess play rules out a pump shaft before it rules out a rough mounting bracket.
  - **Tool gantry** positions the spindle. With limited travel the mill can still machine a small fitting. A long drive axle needs the full stroke.

## Workshop equipment the player can build

- **Electric cargo tug** carries bulky salvage over long distances.

  - **Traction motor, drive axle, wheels and wheel bearings** move the tug. Rewind the motor, mill an axle or salvage wheel bearings. A broken axle strands the load even with a charged battery.
  - **Traction battery and motor controller** supply power and speed control. Salvage a battery or compatible controller. A worn battery shortens range. A destroyed controller leaves the motor idle.
  - **Cargo cradle and equipment socket** secure the filter and accept expedition equipment. Print a fitted cradle or salvage an equipment socket. A damaged cradle still permits an empty scouting run. A damaged socket prevents fitting the winch or borrowed cloak emitter.

- **Gravity feeder** sends loose salvage downhill without power. It can keep feeding a bin during a workshop outage.

  - **Feed hopper** collects a batch above the chute. Cut a replacement hopper from sheet. A cracked hopper spills its load, though the player can still feed the chute by hand.
  - **Gravity chute** guides parts downhill. Clear a jam, form a chute from salvaged drawer slides or print a replacement. A blocked chute leaves the batch in the hopper.

- **Powered conveyor** carries salvage along a lane while its drive has power.

  - **Conveyor belt loop** carries the load. Salvage a replacement for a torn loop. The motor can turn while the load stays put.
  - **Conveyor rollers** support the belt. Free a seized roller or mill a replacement. A dragging roller backs up its lane.
  - **Drive motor** turns the belt. Rewind or salvage the motor. A stopped motor leaves the gravity feeder available for downhill work.

- **Loading arm (inserter robot)** moves one item between a belt, a machine and a storage bin.

  - **Robot arm** reaches and grips the item. The same arm fits the autodoc. Salvage a replacement or carry the robot arm to the infirmary when someone needs treatment. The player can unload the belt by hand.
  - **Drive motor** powers each lift. Rewind the motor or borrow the conveyor’s drive motor. A failed motor leaves the arm idle while the belt keeps moving.

- **Scrap sorting machine (scrap recycler)** separates solid salvage into reusable materials.

  - **Sorting screen and output chutes** grade and route pieces. Cut the screen or print chutes. A torn screen mixes output grades. A broken chute loses one output stream.
  - **Feed rollers, drive shaft and motor** pull material through the sorter. Mill rollers and shafts. Salvage a motor. A broken drive stops every output.

- **Storage container** buffers material or carries a batch on a wagon.

  - **Container walls and dividers** hold and separate parts. Cut sheet walls or print dividers. A cracked wall spills the load. A broken divider mixes two bins.
  - **Lid latch** secures the load in transit. Mill a replacement latch. The bin remains useful for stationary storage while the latch is broken.

- **Cargo wagon** carries intact machinery too large to move by hand.

  - **Wagon bed, wheels, wheel bearings and axles** support and roll the load. Cut the bed, mill the axles and salvage bearings. A broken axle leaves a stationary work platform.
  - **Tow coupling and load cradle** attach the tug and hold fragile cargo. Mill a coupling or print a fitted cradle. A bad coupling prevents towing. A cracked cradle makes the trip unsuitable for an intact water filter.

- **Modular robot chassis** takes interchangeable drive, tool and control assemblies. The service drone is one use for the same stock of robot parts.

  - **Robot frame, joint shafts and tool brackets** support the mechanism. Print frames, mill shafts and cut brackets. An empty frame can be stocked before any electronics are found.
  - **Drone drive motor, drone battery and CPU** power and control a mobile robot. Salvage these components from a service drone or return them to it. Replacing a seized joint restores motion if the motor, battery and CPU still work.

## Class equipment and life-path fittings

These fittings distinguish hulls and vocations. A ship can restore its basic life support while its specialist equipment is still damaged.

- **Cloaking device** conceals part of the stealth ship or its expedition tug.

  - **Cloak generator** supplies every active emitter. Salvage a working generator. Its loss takes the entire cloak offline.
  - **Cloak emitter** conceals the area around its mount. Salvage an emitter or move one from another mount. Losing the stern emitter exposes the unloading area while the bow can remain concealed.
  - **Tug emitter socket** accepts a borrowed hull emitter for a concealed expedition. Salvage a compatible socket. A broken socket leaves the tug exposed while emitters aboard the ship retain their coverage.
- **Survey mast and sampling station** locate wrecks and trace contamination from a pond.

  - **Sensor array, folding mast hinge and sample pump** gather signals and water samples. Salvage sensors, mill the hinge or repair the pump. A jammed mast shortens survey range. A dead pump leaves remote observation available.
- **Cargo ramp, overhead crane and deck lift** move loads through a hauler or between battleship decks.

  - **Ramp hinge, crane trolley, hoist motor and lift rails** support three different movements. Mill a hinge, straighten bent rails or salvage a trolley or motor. A jammed ramp blocks vehicle entry. A failed hoist leaves deck-level hauling possible. A jammed lift cuts off upper decks to heavy loads.
- **Salvage winch and tow gear** recover oversized machines outside a tug.

  - **Winch drum, tow cable and hull tow fitting** pull the load into position. Salvage a drum and rated cable or mill a tow fitting. A broken cable loses pulling reach. A cracked hull fitting prevents towing even with a working winch.
- **Perimeter defense station** protects an approach to an armored berth.

  - **Lookout sensor, control console and powered mount** cover one approach in the game. Salvage the sensor or console, or free a seized mount. A stuck mount leaves a blind approach. A surviving lookout can still warn an unloading crew.
- **Landing beacon and yard radio** guide arriving crews to a shared berth.

  - **Beacon lamp, radio transmitter and antenna mast** provide a local light and a distant signal. Salvage the lamp and transmitter or repair the mast. A dark beacon can still transmit coordinates. A dead transmitter leaves a visible local marker.
- **Parts washer and habitat hose** put surplus clean water to work outside the purifier.

  - **Wash basket, spray nozzle and distribution hose** clean seized parts or feed a crater inlet. Cut the basket, mill the nozzle or mend the hose. A blocked nozzle disables washing. A split habitat hose interrupts pond restoration. Either branch can be isolated while the ship continues making clean water.

## What happens when the water panel breaks?

- **Try the flush at the purifier and at the bridge.** If the local panel is dark and the bridge starts the pump, replace the purifier’s control panel. A person can still run the purifier from the bridge while the AI is offline. With both panels dark, a connected AI core can still run its filtration job.
- **Try another machine on the purifier’s room switch.** If the local flush works and the bridge can reach the other machine alone, inspect the purifier’s network cable. If both machines work locally and neither responds from the bridge, trace their shared route through the room switch and trunk. A core on the purifier’s side of a broken trunk can still supervise it.
- **Lose the last working control route.** With the local panel broken, disconnect the purifier’s cable and the pump idles. The outlet closes and stored water stays clean. Replacing the panel restores local control. Repairing the cable restores any reachable bridge or AI control.
- **Watch the inspection glass.** If the bridge starts the pump and water fills the glass before draining back into the dirty tank, the command got through. Inspect the water filter. A torn filter needs a whole replacement from a compatible wreck.
- **Stranded workshop.** Hand cleaning, rewinding, donor modules and borrowing another wreck’s working tool give the player ways to restore a first fabrication machine. A ruined printer can get a working print head from the yard.

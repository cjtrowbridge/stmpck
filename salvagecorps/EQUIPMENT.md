# Ship equipment and repair

Every carryable part gets a name that tells the player what it is. The passenger wreck contains a **water filter (membrane cassette)**. The cassette is the removable housing. The membrane inside does the filtering. A scavenger can bring home a sound housing with a ruined filter inside.

This is the equipment catalogue for the current ship design. Every hull has a place for the common systems, though a wreck may be missing entire machines. A shuttle can share a tool carriage and fold its autodoc into a bunk. A hauler can give each tool its own station and fit an engine in each nacelle. The [hull layouts](ROADMAP.md#what-a-hulls-shape-lets-you-do) give those choices a physical setting. The [playable draft](README.md#playing-the-draft) currently exercises the water pump and filter recovery.

In the list below, **cut** means laser-cut from sheet, **print** means 3D-print from feedstock, **mill** means machine from solid stock on the CNC mill, and **salvage** means recover a compatible finished part. Each bullet is a repair or inventory item in the proposed design. Smaller details belong to that item unless they have a distinct repair decision.

## Common equipment on every ship

- **Water purifier (water recycler)** turns dirty crater or cabin water into clean water for drinking, washing and pond restoration.

  - **Water intake hose** draws from the crater. Patch a puncture or salvage a replacement hose. A leak starves the pond intake. The cabin return can still supply the purifier.
  - **Debris filter (intake strainer)** catches grit before the pump. Clean the screen or cut a new one from perforated sheet. A clog reduces flow even with a good pump.
  - **Water pump motor** drives the pump. Rewind its coils or salvage a motor. With the motor stopped, stored clean water remains available.
  - **Water pump impeller** pushes water through the filter. Free a seized impeller or mill a replacement. A motor that spins without moving water points to this part.
  - **Water filter (membrane cassette)** separates contaminants from the water. A split membrane sends water back to the dirty tank. Find intact filter material or a complete compatible filter on a passenger ship.
    - **Water filter frame** holds the membrane flat. Print a replacement if the frame is cracked. Good filter material in a warped frame still allows dirty water around the edges.
    - **Water filter seal** closes the gap between the frame and housing. Reseat it or salvage a compatible gasket. A leak here can produce the same failed flush as a torn filter.
  - **Clean-water tank** stores the output. Patch the shell with cut plate. A leaking tank loses its reserve even when the purifier passes a flush test.
  - **Water distribution valve (outlet manifold)** directs clean water to a chosen branch. Mill a stuck valve stem or print a hose coupling. A broken pond outlet can be isolated while the washer and tank stay usable.
  - **Water-level window (inspection glass)** shows whether clean water holds after a flush. Salvage a clear insert. A clouded window hides that diagnostic cue even if the purifier works.
  - **Purifier control panel, network port and pump controller** are separate replaceable control parts, described below. A broken panel can leave a fully functioning purifier. A destroyed pump controller stops it.

- **Air purifier (air recycler)** keeps occupied, sealed compartments habitable.

  - **Ventilation fan** moves air through the purifier. Clean the blades, mill a shaft or salvage the motor. A stopped fan takes its whole air zone out of service.
  - **Air filter (carbon-dioxide scrubber cartridge)** removes carbon dioxide from circulating air. Cut a replacement case and salvage fresh absorbent material. A spent cartridge leaves air moving but limits sealed occupancy.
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
  - **External power socket** accepts a cable from a neighboring wreck. Salvage the contacts and print a cover. A destroyed socket cuts off borrowed power even if the internal wiring is sound.

- **Cooling system** carries machine heat to an exterior radiator.

  - **Coolant pump and coolant pipe** circulate coolant. Rebuild the pump or mill a pipe coupling. A dry or leaking loop forces its heavy machines to idle.
  - **Heat radiator** releases heat outside. Straighten fins or cut replacements. Lost radiator area reduces the sustained load the ship can run.
  - **Temperature sensor** reports overheating. Salvage a sensor. Its machine stays at idle when safe cooling cannot be verified.

- **Propulsion engine** provides thrust. Every hull needs at least one. Larger ships may need several healthy engines to lift a full load.

  - **Engine mount and alignment pins** secure the engine to the hull. Cut a mount plate or mill new pins. A loose engine stays offline even if it runs on the test stand.
  - **Propellant tank and feed pump** store and deliver the engine’s working fluid. Salvage a compatible tank. Rebuild the pump or mill its impeller. An empty tank or failed pump leaves that engine without thrust.
  - **Thrust generator (drive core)** converts the engine’s supply into thrust. Salvage a compatible core if it is destroyed. A one-engine shuttle is grounded. A hauler with a second working engine may still reposition unloaded.
  - **Engine steering motor and angle sensor** aim the engine and report its direction. Rebuild the motor linkage or salvage the sensor. A known fixed angle permits limited thrust. An unknown angle keeps the engine isolated.

- **Hatch and airlock** admit cargo or people and seal occupied rooms.

  - **Hatch door, frame and hinges** define the actual opening. Cut a door patch, straighten the frame or mill a hinge pin. A buckled doorway can pass a person while trapping a loaded stretcher or water filter outside.
  - **Door motor and manual release handle** provide two ways to open the hatch. Salvage the motor or mill a handle. A working handle lets the player board after motor failure.
  - **Airtight door seal and latch sensor** hold pressure and verify closure. Salvage a seal or sensor. A door can close in the yard and still fail its flight pressure check.

- **Bridge navigation console** gives the pilot a fix and control of the working engines.

  - **Navigation receiver and antenna** determine the ship’s position. Salvage the receiver or repair the antenna connection. Losing the fix prevents a plotted departure while dockside work continues.
  - **Flight control panel** accepts steering and thrust commands. Cut a faceplate, print control grips or salvage the input board. A failed panel removes the pilot’s station. A compatible second flight console can take over.

- **Machine controls and data network** let people and the ship AI operate equipment from different locations.

  - **Local control panel** is the screen and controls mounted on a machine. Print buttons, cut the faceplate or salvage the display board. A smashed panel loses local operation.
  - **Remote control panel** operates a connected machine from another room. Salvage a compatible panel or repair its input controls. If it fails, the machine’s own working panel still has direct control.
  - **Machine controller board** turns commands into actions and checks the machine’s interlocks. Salvage a compatible board. If it fails, local panels, remote panels and AI commands all lose control of that machine.
  - **Network socket and transceiver** connect one machine to the data network. Repair the socket or salvage the transceiver. That machine becomes local-only when its link fails.
  - **Network cable and network switch** connect rooms and route commands between branches. Repair a cable or salvage a switch. A cable break isolates its branch. Working equipment on either side can still use its local controls.

- **Automation computer (ship AI core)** schedules filtration, hauling, inspections and other jobs.

  - **AI processor board** runs the automation software. Salvage a compatible processor. A dead processor pauses supervised jobs. A player can take over at a working panel.
  - **AI memory module** holds job plans. Salvage compatible memory. Lost working memory prevents the affected routines from running.
  - **AI cooling fan and power connector** keep the core online. Repair the lead, print a fan duct or salvage the fan motor. An overheated or unpowered core suspends its jobs. A healthy core cut off by a network break can still supervise its own connected segment.

- **Service drone and charging dock** inspect tight spaces, carry parts and change tools. Every hull has provision for at least one drone.

  - **Drone chassis (body frame)** carries the equipment. Print the frame or cut reinforcement plates. A cracked chassis reduces payload or grounds the drone.
  - **Drone drive motor and joints** move the drone. Salvage a motor or mill joint shafts. A seized drive leaves a stationary inspection camera.
  - **Drone gripper and tool socket** pick up cargo and hold tools. Print replacement fingers or mill the socket. A broken gripper leaves a mobile scout that cannot carry the recovered part.
  - **Drone battery, camera and command radio** supply power, vision and orders. Salvage each separately. A dead battery stops the drone. A broken camera prevents visual inspection. Loss of command link makes it park.
  - **Drone docking cradle, charging contacts and charger board** guide the drone home and recharge it. Cut a guide rail, print the cradle, mill a contact mount or salvage the charger board. A healthy drone with a broken charger works only until its battery runs down.

- **Automated medical station (autodoc)** examines and treats injuries.

  - **Patient bed and positioning arm** support the patient and position the treatment tool. Cut bed rails, print supports or mill an arm joint. A seized arm leaves the scanner available for examination.
  - **Diagnostic scanner** identifies the injury. Salvage a calibrated scanner. A working bed and treatment arm cannot select a treatment for an undiagnosed injury.
  - **Medical treatment tool and supply cartridge** deliver the treatment. Salvage the calibrated tool and compatible consumables. A healthy scanner can still identify an injury while the player searches for either.
  - **Sterile water line and fluid coupling** supply clean water for treatments that require it. Print the coupling or salvage the sterile line. A damaged connection suspends those treatments while the diagnostic display remains usable.

## Fabrication machines on every ship

- **3D printer** makes shaped pieces such as bins, duct elbows, gripper fingers and drone body frames.

  - **Material feeder and feed gear** advance printing stock. Clear a jam or mill a gear. A slipping feeder leaves gaps in the part.
  - **Print head, nozzle and heater** deposit material. Clean or replace a clogged nozzle. Salvage a burned heater. A destroyed head prevents printing even with a working carriage.
  - **Print bed and moving carriage** support the part and position the head. Cut a bed plate, print a bracket elsewhere or mill a guide block. Damage at one end of travel can leave enough room for a coupling but too little for a drone frame.

- **Sheet-metal laser cutter** cuts flat components such as bin walls, conveyor rails, robot links and wagon beds.

  - **Laser emitter and focusing lens** produce and focus the cutting beam. Clean and align intact optics. Salvage a cracked lens or failed emitter. A weak beam limits the machine to thin sheet.
  - **Cutting gantry, guide rail and slat bed** position the head and support stock. Mill a guide or cut replacement slats. A bent rail spoils long cuts. Small parts may still fit on the sound side.

- **Computer-controlled milling machine (CNC mill)** cuts precise shafts, mating surfaces, valve seats and axle blocks from solid stock.

  - **Tool spindle, spindle bearings and milling bit** hold and turn the cutter. Reseat the spindle or salvage precision bearings and hardened bits. Excess play rules out a pump shaft before it rules out a rough mounting bracket.
  - **Machine vise and clamping jaws** secure the stock. Mill replacement jaws on a donor machine. A broken clamp prevents securing the next job.
  - **Axis drive screw and position encoder** move the table and measure its travel. Repair the screw mounting or salvage the encoder. Losing one axis limits the shapes the mill can make.

## Workshop equipment the player can build

- **Repair workbench** gives the player a place to clean, disassemble and reassemble recovered equipment before the powered tools come online.

  - **Bench vise and tool clamps** hold a motor or filter housing steady. Mill replacement jaws or recover a complete vise. A broken vise still leaves a sorting surface, but heavy repair jobs need another bench.
  - **Hand-tool set and coil-winding jig** free seized parts and rewind motors. Salvage hand tools or print a jig and mill its spindle. Losing the jig stops rewinding while cleaning and parts swaps remain possible.

- **Electric cargo tug** hauls the level-one filter in a padded cradle and can later pull wagons.

  - **Traction motor, drive axle and wheels** move the tug. Rewind the motor, mill an axle or salvage wheel bearings. A broken axle strands the load even with a charged battery.
  - **Traction battery and motor controller** supply power and speed control. Salvage cells and a compatible controller board. Failed cells shorten range. A destroyed controller leaves the motor idle.
  - **Cargo cradle and equipment socket** secure the filter and accept expedition equipment. Print fitted pads or cut mounting plates. A damaged cradle still permits an empty scouting run. A damaged socket prevents fitting the winch or borrowed cloak emitter.

- **Gravity feeder and conveyor belt** deliver loose salvage to a station.

  - **Feed hopper, chute and side rails** guide the material. Cut rails from sheet or print a chute. A bent chute jams the input even when the belt runs.
  - **Conveyor belt loop, rollers and motor** carry the load. Salvage a belt loop and motor. Mill rollers. A seized roller backs up that lane while adjacent lanes continue.

- **Loading arm (inserter robot)** moves one item between the belt, machine and storage bin.

  - **Arm links and pivot shafts** carry the load. Cut the links and mill the pivots. A seized pivot stops transfer and leaves the belt running.
  - **Gripper fingers and arm motor** grasp and move the item. Print fingers or salvage the actuator motor. Broken fingers drop parts even when the arm reaches the correct bin.

- **Scrap sorting machine (scrap recycler)** separates solid salvage into reusable materials.

  - **Sorting screen and output chutes** grade and route pieces. Cut the screen or print chutes. A torn screen mixes output grades. A broken chute loses one output stream.
  - **Feed rollers, drive shaft and motor** pull material through the sorter. Mill rollers and shafts. Salvage a motor. A broken drive stops every output.

- **Storage container** buffers material or carries a batch on a wagon.

  - **Container walls and dividers** hold and separate parts. Cut sheet walls or print dividers. A cracked wall spills the load. A broken divider mixes two bins.
  - **Lid latch** secures the load in transit. Mill a replacement latch. The bin remains useful for stationary storage while the latch is broken.

- **Cargo wagon** carries intact machinery too large to move by hand.

  - **Wagon bed, wheels and axles** support and roll the load. Cut the bed, mill the axles and salvage bearings. A broken axle leaves a stationary work platform.
  - **Tow coupling and load cradle** attach the tug and hold fragile cargo. Mill a coupling or print fitted cradle pads. A bad coupling prevents towing. Bad pads make the trip unsuitable for an intact water filter.

- **Modular robot chassis** takes interchangeable drive, tool and control assemblies. The service drone is one use for the same stock of robot parts.

  - **Robot frame, joint shafts and tool brackets** support the mechanism. Print frames, mill shafts and cut brackets. An empty frame can be stocked before any electronics are found.
  - **Robot drive motors, battery cells and controller board** turn a chassis into an operating machine. Salvage these finished components. Replacing a broken joint restores motion only if its motor and controller still work.

## Class equipment and life-path fittings

These fittings distinguish hulls and vocations. A ship can restore its basic life support while its specialist equipment is still damaged.

- **Cloaking device** conceals part of the stealth ship or its expedition tug.

  - **Cloak generator, hull emitters and removable tug emitter socket** produce and position coverage. Salvage the generator or emitter. Mill a socket mount. A broken stern emitter exposes the unloading area while another working emitter can still conceal its own sector.
- **Survey mast and sampling station** locate wrecks and trace contamination from a pond.

  - **Sensor array, folding mast hinge and sample pump** gather signals and water samples. Salvage sensors, mill the hinge or repair the pump. A jammed mast shortens survey range. A dead pump leaves remote observation available.
- **Cargo ramp, overhead crane and deck lift** move loads through a hauler or between battleship decks.

  - **Ramp hinge, crane trolley, hoist motor and lift rails** support three different movements. Mill pins and trolley wheels, cut rail mounts and salvage the motor. A jammed ramp blocks vehicle entry. A failed hoist leaves deck-level hauling possible. A jammed lift cuts off upper decks to heavy loads.
- **Salvage winch and tow gear** recover oversized machines outside a tug.

  - **Winch drum, tow cable and hull tow fitting** pull the load into position. Mill a drum shaft, salvage rated cable or cut a mounting plate. A broken cable loses pulling reach. A cracked hull fitting prevents towing even with a working winch.
- **Perimeter defense station** protects an approach to an armored berth.

  - **Lookout sensor, control console and powered mount** cover one approach in the game. Salvage the sensor or console board and repair the mount joint. A stuck mount leaves a blind approach. A surviving lookout can still warn an unloading crew.
- **Landing beacon and yard radio** guide arriving crews to a shared berth.

  - **Beacon lamp, radio transmitter and antenna mast** provide a local light and a distant signal. Salvage the lamp and transmitter or repair the mast. A dark beacon can still transmit coordinates. A dead transmitter leaves a visible local marker.
- **Parts washer and habitat hose** put surplus clean water to work outside the purifier.

  - **Wash basket, spray nozzle and distribution hose** clean seized parts or feed a crater inlet. Cut the basket, mill the nozzle or mend the hose. A blocked nozzle disables washing. A split habitat hose interrupts pond restoration. Either branch can be isolated while the ship continues making clean water.

## What happens when the water panel breaks?

- **Purifier with a broken local control panel.** If power, intake, pump, water filter and machine controller work, there are two ways to keep producing clean water.

  - **Bridge control panel over the ship network.** A person can run a flush from the bridge even with the AI core offline. Losing the bridge panel leaves AI supervision available if its core and link work.
  - **Ship AI core over the ship network.** The core runs a filtration job with both human-facing panels dark. If the core fails, the pump idles until a person takes over at a working panel.
  - **Failed purifier network port.** Both remote routes use this port. Lose it while the local panel is broken and the pump idles, the outlet closes, and stored water stays clean. Repair the local panel to operate the purifier directly, or restore the network to operate it remotely.
- **Purifier that accepts a command but fails its flush.** If the bridge starts the pump and the inspection glass drains, the command reached the machine. Inspect the water filter membrane, frame and seal. If a local flush succeeds but the bridge cannot reach the purifier, inspect the network lead or transceiver. Those observations send the player looking for different spare parts.
- **Stranded workshop.** Hand cleaning, rewinding, donor modules and borrowing another wreck’s working tool give the player ways to restore a first fabrication machine. A ruined printer can get its replacement bracket from the yard.

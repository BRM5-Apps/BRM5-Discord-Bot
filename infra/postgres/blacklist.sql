-- ============================================================
-- Seed data from PLATINUM FIVE Blacklists & Warnings spreadsheet
-- Auto-generated - these INSERTs don't reference FK columns
-- (factionId, userId, issuedBy) since those users/factions may
-- not exist yet. Those FKs can be linked later via UPDATE.
-- ============================================================

BEGIN;

-- ============================================================
-- FACTION BLACKLISTS
-- ============================================================

INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('EC Team 7', 'swrb
(727360977838014466)', NULL, 'Permanent', NULL, '2022-10-16', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('CHVK Wagner', 'Dingo#8856
(778649695010160681)', 1030928186059522170, 'Permanent', NULL, '2022-10-24', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Shadow Company', 'Silverhawk17176
(727360977838014466)', 1038317952518336583, 'Permanent', NULL, '2022-11-15', 'C1-3, C1-4', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Crimson Company', 'hgotisguy123_2
(592019005477355521)', NULL, 'Appealed', '2023-01-13', '2023-01-01', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('United States Armed Forces', 'standy_1001
(833848857972572203)', 948207334004523039, 'Appealed', '2023-02-12', '2023-01-03', 'C1-3, C1-4', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Krieg', 'DefeaterFin
(312983143151829002)', 828685736182022164, 'Appealed', '2023-02-19', '2023-01-19', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Blood Special Forces', '! Bloodmoon#2746
(529683071105105920)', 948599300370337842, 'Permanent', NULL, '2023-03-29', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Israeli Defense Force', 'MuscleJanitor#6315
(479382003536494592)', 735671200126206035, 'Appealed', '2024-01-12', '2023-05-23', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Delta 0-8', 'sunsailer1 
(658795605866577920)', 795467594668703814, 'Appealed', '2024-03-24', '2023-06-01', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Grenadier Guards', 'AlfonsoOrigin
(316152123500920833)', 985476921951387728, 'Appealable', '2024-03-24', '2023-08-08', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Special Operations Task Force "Crimson"', 'smileyhappytdm
(601095665061199882)', 1064007567577202748, 'Appealed', '2024-07-27', '2023-08-17', 'C1-2', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Special Air Service | BRM5', 'KyleZport
(533636766184243222)', 1180513471843029073, 'Permanent', NULL, '2024-01-24', 'C1-2', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Federal Service of the Troops of the National Guard of the Russian Federation', 'fritzz_gg
(421306543464513536)', 1081657121743044728, 'Appealable', '2024-08-12', '2024-01-25', 'C1-3, C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Olympus', 'red_0639
(289734178226831370)', 985425278169935893, 'Appealed', '2024-08-12', '2024-02-21', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Atlas Corporation', 'Drx7m
(1047185343440490546)', 1199602664858734662, 'Appealable', '2024-04-09', '2024-03-04', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Blackcell Ops', 'veliking
(629903774701453313)', 1141307043765043300, 'Appealed', '2024-10-27', '2024-05-20', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Midas Solutions', 'strigoi7429
(455422286250508293)', 1202297512971472926, 'Appealed', '2024-08-19', '2024-05-24', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('BMB Task Force', 'perrrkele_s
(1227610651388674098)', 976915998139633685, 'Appealed', '2024-08-07', '2024-05-24', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Revenant Division', 'unitsamsara
(341951375879569408)', 589468758880550932, 'Appealed', '2025-09-23', '2024-06-09', 'C1-2', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Blackout PMC', 'theboyofstuff
(383806109900603402)', 710461772280102944, 'Appealed', '2025-04-02', '2024-06-20', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Blackwatch Paramilitary Services', 'snk_noob
(786763229886939146)', 1143450705286406185, 'Appealable', '2025-01-27', '2024-06-27', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('33rd Infantry Battalion', 'jbaker535
(776188747880333353)', 1155512903168958638, 'Appealed', '2025-10-26', '2024-07-31', 'C1-2, C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Stormwatch Defense Company', 'winter_paradox
(340639661980516352)', 987179162433359912, 'Appealable', '2025-02-19', '2024-08-19', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Blacklight Regiment', '1_bee 
(868869483945656351)', 1270236904805240852, 'Appealable', '2024-12-19', '2024-08-19', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('NE-SOB PMC', 'nub6620
(859973063218692107)', 1114201977455378454, 'Appealed', '2025-03-19', '2024-08-19', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Saka 44th Division', 'e6gy.asc
(843845171539083265)', 1266002291312558080, 'Appealable', '2025-02-19', '2024-08-19', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Armed Forces of the Russian Federation', 'exvistify
(989958134359531520)', NULL, 'Permanent', NULL, '2025-02-10', 'C3.1-2', NULL, true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('People''s Army of Ronograd', 'equinox38
(311826110948048897)', 806383296984252426, 'Permanent', NULL, '2025-02-16', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Blackridge LLC', 'jack_928
(824449278419402764)', 1089192007081144391, 'Appealable', '2025-08-22', '2025-02-22', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Lance Corps PMC', 'deadly_duo
(419397042595430400)', 1333014860933632070, 'Appealed', '2025-11-18', '2025-04-23', 'C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Special Forces Regiment', 'wanchoa1
(917716942767423518)', 1350052739803123732, 'Appealable', '2025-08-11', '2025-05-08', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('UN Ronograd Strike Force', 'boujordy
(904301473070985286)', 1017051929207132220, 'Appealable', '2026-01-17', '2025-07-17', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Marauder Mercenary Corps', 'dawnactual
(1171792877362368525)', 1332261538052050964, 'Appealed', '2026-01-21', '2025-09-19', 'C1-2, C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Nemesis Insurgent Army', 'biggest_vin
(1276950695391793246)', 1406986411814682624, 'Permanent', NULL, '2025-09-27', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('United Divisions of Defense', 'hammertimes
(632399704805736483)', 745769689854246942, 'Appealed', '2026-02-13', '2025-09-27', 'C1-2, C1-3', 'Evidence', false);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('1 Armia Mozowsza', 'mikoleuszek
(1064582486639788062)', 1343595604391231559, 'Permanent', NULL, '2025-10-18', 'C1-2, C1-3, C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('United States Defense Force', '.0.o0
(1125515746139701358)', 1401244278562226217, 'Appealable', '2026-02-18', '2025-10-18', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Naval Special Warfare Development Group', 's_element
(308592346260307968)', 1341729113341296700, 'Appealable', '2026-01-19', '2025-10-19', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Joint Task Force Phoenix', 'alterthercules80
(815105379935322114)', 1373937973237776394, 'Appealable', '2026-05-05', '2025-11-05', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('5. Komando Tugayı #KKK
#Saltanat (Alias)', 'stormyamasubay
(709733328416276511)', 1365046310084018236, 'Appealable', '2026-11-16', '2025-11-16', 'C1-3, C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Naval Special Wafare', 'sskater_15
(1194367368755949659)', 1436747338650619967, 'Appealable', '2026-02-16', '2025-11-16', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('The Arteidian Empire', 'qwerh8
(1380644693355925626)', 1317661892306538598, 'Permanent', NULL, '2025-11-18', 'C1-3, C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('75th ranger regiment 1st BAT', 'fish87009
(1093647996421415042)', 1406333854876303571, 'Appealable', '2026-02-18', '2025-11-18', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('75th Ranger Regiment // BRM5', 'xbedis (823604068240195696)', 1313166303363727442, 'Appealable', '2026-06-01', '2025-12-01', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('The Zeus Corporation', 'Hippie Mike (545003814651035660)', 923050071237484604, 'Appealable', '2026-06-01', '2025-12-01', 'C1-2', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Sentinel Overseas Operation Company', 'mischibos (1424021583558873108)', 1424074595228586065, 'Appealable', '2026-06-01', '2025-12-01', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('The Redwater Collective', 'pastylvania (691739134074814514)', 1402768682907860992, 'Appealable', '2026-06-01', '2025-12-01', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Azurite Security Group', '.samich
(209338715166736384)', 1382178873214763160, 'Appealable', '2026-06-02', '2025-12-02', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('1st Marine Expeditionary Force', 'snowy_corpsman
(912497646994862080)', 1402457574166626396, 'Permanent', NULL, '2025-12-06', 'C1-3, C1-2', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Sumwhere in Afghanistan', 'patoseps (1100179597632483338)', 1398854199885824030, 'Permanent', NULL, '2025-12-07', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Special Forces Faction', 'Mr_Ghost (1178041214273081396)', 1386058745276137632, 'Appealable', '2026-06-17', '2025-12-17', 'C1-3, C1-5', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Forward Resistance Force', 'Jameshook101 (1140718496347594772)', 1390102966077227179, 'Appealable', '2026-06-17', '2025-12-17', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('2nd Btl | 75th Ranger Regiment', '715_team0714 (1142117820591775866)', 1441287987739627550, 'Permanent', NULL, '2026-01-07', 'C2-8', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('United Mercenary Attack Force', 'dr_disasters (746258999103586374)', 1409320792650416249, 'Appealable', '2026-03-29', '2025-12-29', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('GHOST DIVISION', 'bolognesee.
(1198928669998059520)', 1198994076981264515, 'Permanent', NULL, '2025-12-29', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Overwatch PMC', 'twisted_twitch2314
(1422813729598210098)', 1425784295024234498, 'Permanent', NULL, '2025-12-31', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('JW 2305 GROM', 'czekolada_milka312 (1284199691415715912 
)', 1359869829225648170, 'Permanent', NULL, '2026-01-04', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Soder Legion', 'ironclonny (1137008205487145123)', 1337058668566417529, 'Permanent', NULL, '2026-01-06', 'C1-2,C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Legio Phantom HQ', 'itsraptorz (697234202445479987)', 1410273249333346366, 'Permanent', NULL, '2026-01-06', 'C1-5', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('1st Black Southern Sabre', 'Wombr.Jnr (1232293466675871812)', 1105417117777547285, 'Appealable', '2026-07-07', '2026-01-07', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('2nd Ranger Battalion', 'zepchon_72645 (1321395854501740564)', 1429490975994150944, 'Appealable', '2026-07-10', '2026-01-10', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Joint Task Force: "Hallowed Saints"', 'mullervq
(1151370328958844988)', 1130386327947456605, 'Appealable', '2026-08-10', '2026-01-10', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Nightfall Corps', 'speakdollars (749326336908329010)', 1315351904376848434, 'Appealable', '2026-07-14', '2026-01-14', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Joint Task Force Alpha', 'bandotopflok_20588
(1361129955953610963)', 1433972354043613279, 'Appealable', '2026-06-15', '2026-01-15', 'C2-8', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Jednostka Wojskowa Komandosów', 'kombucz_ (946682136004550666)', 1122268628998438922, 'Permanent', NULL, '2026-01-15', 'C1-7', NULL, true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('1 Brygada Piechoty', 'dirti123
(734882985660121088)', 1459892748407668739, 'Appealable', '2026-06-20', '2026-01-20', 'C1-2', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Division Delta', 'elouan_cdrz
(915614392668811274)', 1155567321423810643, 'Appealable', '2026-03-20', '2026-01-20', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('CAG, A Squadron', 'stunnaggs
(772205683256066079)', 1440600127977816107, 'Permanent', NULL, '2026-01-25', 'C1-8', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('ARIG', 'itzbriz_
(805082571120967721)', 1454969975251927073, 'Appealable', '2026-06-25', '2026-01-25', 'C1-8', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Black Eagle Tactical Private Unit', 'hirafifi 
(1213109024887808030)', 1333133342106849383, 'Permanent', NULL, '2026-01-25', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Shadow Legion FR', 'klaynight? (457275321171968000)', 1429580841797030050, 'Permanent', NULL, '2026-01-26', 'C2-8, C1-4, C1-5', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Legion 404', 'kubii__._ (1201171452892811305)', 1408814963488981114, 'Permanent', NULL, '2026-01-27', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('ASC | 22nd All-star Corp.', 'coreyway2wierd
(1050480615042060330)', 1462508469973155943, 'Appealable', '2026-04-01', '2026-02-01', 'C1-5', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Shadow Company', 'janjelke (881479387822841886)', 1459269475869130795, 'Permanent', NULL, '2026-01-31', 'C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('United Kingdom Special Air Service', 'revilomyggbass (1089138300368978010)', 1456600247143891068, 'Appealable', '2026-08-06', '2026-02-06', 'C2-8', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('JW 1182 GROT', 'mruczeus (531465187480436738)', 1272242998792552548, 'Permanent', NULL, '2026-02-07', 'C1-1, C1-2, C1-3, C1-4, C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Jednostka Wojskowa ''Cichociemni'' 2305 GROM', '_kubix201016v_ (1456609839823192191)', 1457380531921752237, 'Permanent', NULL, '2026-02-13', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('2nd Battalion, 7th Marine Regiment', 'ggenezaa (1242036212458324059)', 1437181985737937019, 'Permanent', NULL, '2026-02-13', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Grupa Komandosów BRM5', 'kiepyt66
(1371136845231951876)', 1469077932701122582, 'Permanent', NULL, '2026-02-17', 'C1-2', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Placówka 104', 'the_trech
(924720413769101372)', 1337432269366886473, 'Appealable', '2026-05-19', '2026-02-18', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('PMC "VIKHR"', 'molturio 
(989630479097528330)', 1449032432752791575, 'Appealable', '2026-08-18', '2026-02-18', 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Skaraborg Regiment', 'hosmore
(1326260506272731238)', 1328442240225509416, 'Appealable', '2026-08-21', '2026-02-21', 'C1-3', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Shadow Company | SC', 'robloxyp9
(1394746057069690962)', 1472318932072398850, 'Permanent', NULL, '2026-02-22', 'C1-7', 'Evidence', true);
INSERT INTO "FactionBlacklist" ("factionName", "factionOwner", "serverId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Task Force 009', 'goss0912
(689626812778938398)', 1185472373059756063, 'Permanent', NULL, '2026-03-08', 'C1-3', 'Evidence', true);

-- ============================================================
-- FACTION WARNINGS
-- ============================================================

INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (1, 'United States Marine Corps', 'barturtle
(996200796779728948)', 1378552163898490972, 'Expired Warning', NULL, '2026-01-05', 'C1-2', 'Evidence', false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (2, 'SEAL Team 3', '.adennc
(1181228425214693446)', 1421719823016136746, 'Expired Warning', NULL, '2026-01-12', 'C1-8', 'Evidence', false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (3, 'Veil Division', 'timthatkid
(1224489053404004445)', 1378463118304477184, 'Major Warning', '2026-02-15', NULL, 'C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (4, '3 Commando Brigade', 'lilnappyboyyyyy
(510618987609194527)', 1313614802282614845, 'Expired Warning', NULL, '2025-10-24', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (5, '2nd Ranger Battalion (RU)', 'tupuct
(992420617393545276)', NULL, 'Expired Warning', NULL, '2025-10-31', 'C2-5', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (6, 'United States Marine Corps', 'barturtle
(996200796779728948)', 1378552163898490972, 'Appealed', '2026-03-01', NULL, 'C1-3', 'Evidence', false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (7, '2nd Ranger Battalion (RU)', 'tupuct
(992420617393545276)', NULL, 'Expired Warning', NULL, '2025-11-01', 'C2-5', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (8, 'Polaris Industries', '_northdakota_
(1221617895126208624)', 1373103081658781746, 'Major Warning', '2026-04-26', NULL, 'C1-7', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (9, 'United Nations Peacekeeping Force', 'smrt6294
(710774101798551562)', NULL, 'Expired Warning', NULL, '2025-11-03', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (10, 'Black Talon Company', NULL, NULL, 'Major Warning', '2026-03-01', NULL, 'C2-5', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (11, 'Tactical Whiteout', 'scyive2_
(991272076155568138)', 1428030156374802464, 'Major Warning', '2026-01-03', NULL, 'C2-6', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (12, 'Regimental Reconnaissance Company (RSTB)', 'bandotopflok_20588
(1319188397494898700)', 1433972354043613279, 'Major Warning', '2026-02-04', NULL, 'C2-5', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (13, 'United States Marine Corps', NULL, NULL, 'Expired Warning', NULL, '2025-11-12', 'C2-10', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (14, 'Special Operations Command [''USASOC'']', 'priesttylerj
(1004738811537924239)', 1439419479787307143, 'Major Warning', '2026-02-22', NULL, 'C1-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (15, '7th Special Forces Group', 'newgrant
(1250453263632044212)', 1432356462239158324, 'Expired Warning', NULL, '2025-11-24', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (16, '7th Special Forces Group', 'newgrant
(1250453263632044212)', 1432356462239158324, 'Expired Warning', NULL, '2025-11-27', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (17, '7th Special Forces Group', 'newgrant
(1250453263632044212)', 1432356462239158324, 'Appealed', '2025-12-03', NULL, 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (18, '2nd Echotack Battalion', NULL, NULL, 'Expired Warning', NULL, '2025-11-28', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (19, 'Spearhead Operations Command', NULL, NULL, 'Expired Warning', NULL, '2025-11-28', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (20, 'Military Intelligence & Response Command', NULL, NULL, 'Expired Warning', NULL, '2025-11-29', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (21, 'Special Forces Faction', 'Mr_Ghost (1178041214273081396)', NULL, 'Major Warning', '2026-03-01', NULL, 'C1-5', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (22, 'United Nations Peacekeeping Force', 'smrt6294
(710774101798551562)', 1414131899676233811, 'Major Warning', '2026-03-01', NULL, 'C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (23, 'Swedish Armed Forces', 'southkorea2006 (424467630288666625)', 1197674254565658825, 'Major Warning', '2026-03-01', NULL, 'C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (24, '2nd Echotack Battalion', NULL, NULL, 'Expired Warning', NULL, '2025-12-25', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (25, '2nd Echotack Battalion', NULL, NULL, 'Major Warning', '2026-02-12', NULL, 'C2-2', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (26, 'CIS/RU | 8th Guards Combined Arms Army of the Russian Federation', NULL, NULL, 'Major Warning', '2026-02-15', NULL, 'C1-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (27, '2nd Btl | 75th Ranger Regiment', '715_team0714 (1142117820591775866)', 1441287987739627550, 'Major Warning', '2026-02-15', NULL, 'C2-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (28, 'BRM5 PvP Competitive', '7f.t', 895097547645923328, 'Major Warning', '2026-03-16', NULL, 'C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (29, 'Royal Thai Army Special Warfare Command | RTA SWC', 'bonquesto.
(1222021966588936283)', 1439283507770818642, 'Major Warning', '2026-03-20', NULL, 'C2-6', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (30, '1st Light Reaction Company', NULL, NULL, 'Expired Warning', NULL, '2025-12-31', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (31, 'Marinejegerkommandoen', 'https103 (1073981396122611804)', 1449359009172820031, 'Major Warning', '2026-03-23', NULL, 'C1-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (32, 'Olympus', '08red
(289734178226831370)', 985425278169935893, 'Major Warning', '2026-03-26', NULL, 'C2-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (33, 'Cascadian Armed Forces [CASF]', 'valktovia
(824154609702141963)', 1454227367672283253, 'Major Warning', '2026-03-26', NULL, 'C1-2, C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (34, 'Egyptian Special Forces', 'omar053254 (1380943733750763661)', NULL, 'Major Warning', '2026-04-04', NULL, 'C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (35, 'PMC "Altrais"', NULL, NULL, 'Expired Warning', NULL, '2026-02-07', 'C2-2, C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (36, 'CJTF-72', 'scuvzz (774431066751893515)', 1435171666278875148, 'Major Warning', '2026-04-10', NULL, 'C1-3, C1-2', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (37, 'Skaraborg Regiment', NULL, NULL, 'Minor Warning', NULL, '2026-04-10', 'C2-8', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (38, 'Task Force "Crimson Skull"', 'lighteningtaha
(920329508370907187)', NULL, 'Expired Warning', NULL, '2026-01-17', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (39, 'Rapid Onset Force', '_iscorpion
(653593905257906198)', 1338537648482029721, 'Expired Warning', NULL, '2026-01-23', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (40, 'The Isle Uprising', 'crashgamess
(525661177121079296)', 1244315515623571607, 'Minor Warning', NULL, '2026-03-25', 'C1-2', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (41, 'Task Force 141', 'sadece_kara
(1176887372160434256)', 1051900288132456560, 'Major Warning', '2026-05-25', NULL, 'C1-3', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (42, 'The Black Angels', NULL, NULL, 'Expired Warning', NULL, '2026-01-29', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (43, 'Marauders Group', NULL, NULL, 'Expired Warning', NULL, '2026-02-04', 'C2-11', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (44, 'Marauders Group', NULL, NULL, 'Major Warning', '2026-02-07', NULL, 'C2-11', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (45, 'VECTOR SERIOUS GAMES', NULL, NULL, 'Expired Warning', NULL, '2026-02-14', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (46, 'Rapid Onset Force', '_iscorpion
(653593905257906198)', 1338537648482029721, 'Major Warning', '2026-02-12', NULL, 'C2-4', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (47, 'Rapid Onset Force', '_iscorpion
(653593905257906198)', 1338537648482029721, 'Major Warning', '2026-02-12', NULL, 'C2-4', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (48, 'PMC "Altrais"', NULL, NULL, 'Expired Warning', NULL, '2026-02-15', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (49, 'U.S. Special Operation Command', NULL, NULL, 'Expired Warning', NULL, '2026-02-16', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (50, 'U.S. Special Operation Command', NULL, NULL, 'Expired Warning', NULL, '2026-02-17', 'C2-4', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (51, 'Task Force Dawn', NULL, NULL, 'Expired Warning', NULL, '2026-02-19', 'C2-11', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (52, 'Task Force Dawn', NULL, NULL, 'Expired Warning', NULL, '2026-02-20', 'C2-11', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (53, 'Rapid Onset Force', '_iscorpion
(653593905257906198)', 1338537648482029721, 'Major Warning', '2026-02-15', NULL, 'C2-4', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (54, '[USMC] United States Marine Corps', 'flame_lance10
(1433740654801977355)', 1438148525870415928, 'Major Warning', '2026-03-19', NULL, 'C1-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (55, 'Pallas Collective', 'grimhorzz_official
(764148177313595402)', 1437876764172091414, 'Major Warning', '2026-05-22', NULL, 'C2-8', 'Evidence', true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (56, '75 Crusade Anti-terrorist Regiment', 'klyxafx
(1391988609892220938)', NULL, 'Expired Warning', NULL, '2026-03-08', 'C2-2', NULL, false);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (57, '75 Crusade Anti-terrorist Regiment', 'klyxafx
(1391988609892220938)', NULL, 'Minor Warning', NULL, '2026-03-15', 'C2-2', NULL, true);
INSERT INTO "FactionWarning" ("caseNumber", "factionName", "factionOwner", "serverId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (58, 'Special Activities Center Special Operations Group', 'ilovecats.9466
(944673036597080154)', NULL, 'Minor Warning', NULL, '2026-03-10', 'C2-2', NULL, true);

-- ============================================================
-- USER BLACKLISTS
-- ============================================================

INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('standy#8807', 'standy_1001', '833848857972572203', 'Appealed', '2025-02-22', '2023-01-03', 'C1-3, C1-4', 'Evidence', false);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('morgans7mon', NULL, '989958134359531520', 'Permanent', NULL, '2024-02-25', 'C1-7', NULL, true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('cpt_deezer', NULL, '898923912946130945', 'Permanent', NULL, '2024-02-28', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('czekolada_milka312', 'TwojaStaryWendkarz', '1284199691415715912', 'Permanent', NULL, '2025-10-18', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('bush._', 'Omega10134', '759860772447977473', 'Appealable', '2026-04-22', '2025-10-22', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('anzac707', 'Anzac707', '543732133072470044', 'Appealable', '2026-04-26', '2025-10-26', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('sheiikuh
(Click to See All)
intrined
starrmu
dayuuejln
sleeptical
Dexeereds
charlatans
n_aturalselection
4DoorsMoreWhr3es
HouthiPCSmallGroup
ci6a', 'Rico_Country', '1033139444313768056', 'Permanent', NULL, '2025-11-03', 'C1-2, C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('rufus_the_cow', NULL, '1166895605814132801', 'Appealable', '2026-05-03', '2025-11-03', 'C1-3', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('cameron34a_09244', 'TralaleoTralala2224 
(Click to see all)
Bouskila111
BTCCCG
BTCKANEKI
bwunnimatter
Froozy_S
RINKAKUSHARD
iiAtomic_Glitchii', '1433912187721617590', 'Permanent', NULL, '2025-11-10', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('stormyamasubay
(Click to See All)
demirrkk
lusars
rimurutempest26
meowwwzz0
rotseakh
sildimseni
1668120517
melisa022308
wesa.sa
emirhanzxd8
sedocumm
13.wq
batanimuhafiz', NULL, '709733328416276511
(Click to See All)
730790061326467192
898621256423850044
1097228228160131162
935321807974723604
998293411025125446
1005146919179399318
1233150233433735189
1378773854192926892
822471397191319583
373451340673712139
1229545131326177350
668058384540499988
1008065508970598561', 'Appealable', '2026-11-16', '2025-11-16', 'C1-3, C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('robloxlegoworker325322000
germansoldiervetearn', 'robloxlegoworker325322000
germansoldiervetearn', '1440052034479984682
1440030875193577573', 'Permanent', NULL, '2025-11-18', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('invejadu_', NULL, '1400665902428459100', 'Permanent', NULL, '2025-12-01', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('truedrussiantigershark
(Click to See All)
bandera1959ukraineslava
.dramilo
john_applebees
.anlokal_
ukrainianpatriot1991
ali_bunka400_63718', NULL, '1100903240280842280
(Click to See All)
1363553013280674112
1363605182520234054
1371600902141775982
1171664795645263962
966876185550270514
1254330020650811472', 'Permanent', NULL, '2025-12-01', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('Kj4life8695', NULL, '1082403180668797009', 'Permanent', NULL, '2025-12-01', 'C1-3', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('callsignriver', NULL, '1116483311360016444', 'Permanent', NULL, '2025-12-07', 'C1-3', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('reds9666', NULL, '920489316898189312', 'Permanent', NULL, '2025-12-07', 'C1-3', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('2wice', 'Turbo2wice', '962101443811217418', 'Permanent', NULL, '2025-12-08', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('semitruck
(Click to See All)
demolisherofworlds', NULL, '1341062211572994048 (Click to See All)
1028352966157160538', 'Appealable', '2026-12-15', '2025-12-15', 'C1-5', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('sherunfrmme', NULL, '1356090751481807011', 'Permanent', NULL, '2025-12-15', 'C1-3', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('ilovetoscam
(Click to See All)
21xm
poinesh
pesimdeler', NULL, '1133467490442293369 (Click to See All)
369563461681938440 1436869086435872850 1226342099612471366', 'Permanent', NULL, '2025-12-15', 'C1-5', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('whyami0973
(Click to See All)
kxz_darth', NULL, '1008634422100238388 (Click to See All)
1330001216943423522', 'Permanent', NULL, '2025-12-19', 'C1-2', NULL, true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('york_town', NULL, '1161560336382558219', 'Appealable', '2026-04-26', '2025-12-26', 'C2-8', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('firejamie2', NULL, '1090340383654944798', 'Permanent', NULL, '2025-12-26', 'C1-2, C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('pitchmaestro', 'MasterCodyBennet', '1117738513056661584', 'Appealable', '2026-07-04', '2026-01-04', 'C1-4, C1-8', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('theonetruegameryes mikemagic1312', NULL, '984035719972552744 741268999911899178', 'Permanent', NULL, '2026-01-10', 'C1-3', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('opgodly', 'Opgodly1', '1411078947520647189', 'Permanent', NULL, '2026-01-21', 'C1-2, C1-3, C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('PiercingBlade 
flipflops', NULL, '1358783094240579684
1456934287554252895', 'Permanent', NULL, '2026-01-28', 'C1-4, C1-5', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('revilomyggbass', NULL, '1089138300368978010', 'Appealable', '2026-08-06', '2026-02-06', 'C2-8', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('magma8505
ragepika07', 'TralaleoTralala2224
Bouskila111', '353649958848692224
1456863243724132392', 'Permanent', NULL, '2026-02-19', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('zxcbalt1ka', NULL, '425921806596177921', 'Permanent', NULL, '2026-02-21', 'C1-7', 'Evidence', true);
INSERT INTO "UserBlacklist" ("discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "sanctionDate", violations, evidence, "isActive")
  VALUES ('designrhabits
(Click to See All)
flyestkorea
victoryrisesdeathdescends
losercat06
urielfromheaven
limitedaccountofdoom23298', 'flyestkorea', '500437953852473374
(Click to See All)
1311141397436567572
1270808242989301833
1408707324293677056
1450995409588719837
1334092706514735134
1456863243724132392', 'Permanent', NULL, '2026-02-25', 'C1-3, C1-4, C1-5, C1-7, C3.1-3', 'Evidence', true);

-- ============================================================
-- USER WARNINGS
-- ============================================================

INSERT INTO "UserWarning" ("caseNumber", "discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (1, 'visal1539', 'visaldfg', '910153642957492245', 'Major Warning', '2026-03-01', NULL, 'C2-8', 'Evidence', true);
INSERT INTO "UserWarning" ("caseNumber", "discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (2, 'minniman2012', NULL, '1178041214273081396', 'Major Warning', '2026-02-20', NULL, 'C1-5', 'Evidence', true);
INSERT INTO "UserWarning" ("caseNumber", "discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (3, 'Jayden_TheBoy', 'JayDen_theboy665', '785295540237762580', 'Major Warning', '2026-05-21', NULL, 'C1-4, C1-7', 'Evidence', true);
INSERT INTO "UserWarning" ("caseNumber", "discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (4, 'not_guitar_but_acustic', 'emilio09026', '986423215154937856', 'Major Warning', '2026-03-01', NULL, 'C1-7', 'Evidence', true);
INSERT INTO "UserWarning" ("caseNumber", "discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (5, 'dee4k_2', NULL, '938097689898410014', 'Major Warning', '2026-04-10', NULL, 'C1-7', 'Evidence', true);
INSERT INTO "UserWarning" ("caseNumber", "discordUsername", "robloxUsername", "discordUserId", status, "appealDate", "expirationDate", violations, evidence, "isActive")
  VALUES (6, 'm50.daddyman', NULL, '542725658099580940', 'Major Warning', '2026-05-01', NULL, 'C1-4', 'Evidence', true);

COMMIT;

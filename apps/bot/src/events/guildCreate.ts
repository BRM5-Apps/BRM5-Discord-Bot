import { Events, Guild } from 'discord.js';
import { Event } from '../interfaces';

async function createFactionForGuild(guild: Guild): Promise<void> {
    const apiBaseUrl = process.env.BOT_API_URL;
    const botApiKey = process.env.BOT_API_KEY;

    if (!apiBaseUrl || !botApiKey) {
        console.warn('Skipping faction index upsert: BOT_API_URL or BOT_API_KEY is missing.');
        return;
    }

    const url = `${apiBaseUrl.replace(/\/$/, '')}/api/v1/bot/factions/index`;

    try {
        const response = await fetch(url, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'x-bot-api-key': botApiKey,
            },
            body: JSON.stringify({
                guildId: guild.id,
                factionName: guild.name,
                ownerUserId: guild.ownerId ?? null,
                memberCount: guild.memberCount ?? 0,
                joinedAt: new Date().toISOString(),
            }),
        });

        if (response.ok) {
            console.log(`Faction index upserted for guild ${guild.name} (${guild.id})`);
            console.log(`Response: ${await response.text()}`);
            return;
        }

        const errorText = await response.text();
        console.error(`Failed to upsert faction index for ${guild.id}: ${response.status} ${errorText}`);
    } catch (error) {
        console.error(`Error upserting faction index for guild ${guild.id}:`, error);
    }
}

const event: Event = {
    name: Events.GuildCreate,
    once: false,
    execute: async (_, guild: Guild) => {
        console.log(`Joined guild: ${guild.name} (${guild.id})`);

        await createFactionForGuild(guild);
    },
};

export default event;
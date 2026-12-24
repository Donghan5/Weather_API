import { Inject, Injectable, InternalServerErrorException, Logger } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import axios from 'axios';
import { Redis } from 'ioredis';
import { REDIS_CLIENT } from '../redis/redis.module';

const CACHE_TTL_SECONDS = 12 * 60 * 60;
const REQUEST_TIMEOUT_MS = 10_000;

/** The JSON document of the weather API, passed on unchanged. */
type Weather = Record<string, unknown>;

@Injectable()
export class WeatherService {
	private readonly logger = new Logger(WeatherService.name);

	constructor(
		private readonly config: ConfigService,
		@Inject(REDIS_CLIENT) private readonly redis: Redis,
	) {}

	/** Answers from the cache and asks the weather API when the cache has no answer. */
	async getWeather(city: string): Promise<Weather> {
		const cacheKey = `weather:${city.toLowerCase()}`;

		const cached = await this.redis.get(cacheKey);
		if (cached) {
			this.logger.log(`Cache hit for ${city}`);
			return JSON.parse(cached);
		}

		this.logger.log(`Cache miss for ${city}`);
		const weather = await this.fetchWeather(city);
		await this.redis.set(cacheKey, JSON.stringify(weather), 'EX', CACHE_TTL_SECONDS);
		return weather;
	}

	private async fetchWeather(city: string): Promise<Weather> {
		const baseUrl = this.config.get('WEATHER_API_BASE_URL');
		try {
			const { data } = await axios.get<Weather>(`${baseUrl}/${encodeURIComponent(city)}`, {
				params: {
					key: this.config.get('WEATHER_API_KEY'),
					unitGroup: 'metric',
					contentType: 'json',
				},
				timeout: REQUEST_TIMEOUT_MS,
			});
			return data;
		} catch (error) {
			// Only the message: the full axios error contains the API key.
			this.logger.error(`Weather API: ${(error as Error).message}`);
			throw new InternalServerErrorException('Failed to fetch weather data');
		}
	}
}

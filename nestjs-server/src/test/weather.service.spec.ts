import { InternalServerErrorException, Logger } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import { Test } from '@nestjs/testing';
import axios from 'axios';
import { REDIS_CLIENT } from '../redis/redis.module';
import { WeatherService } from '../weather/weather.service';

const PARIS = { city: 'Paris', temp: 20 };
const SETTINGS: Record<string, string> = {
	WEATHER_API_KEY: 'test-api-key',
	WEATHER_API_BASE_URL: 'http://api.weather.com',
};

describe('WeatherService', () => {
	const redis = { get: jest.fn(), set: jest.fn() };
	const request = jest.spyOn(axios, 'get');
	let service: WeatherService;

	beforeEach(async () => {
		jest.resetAllMocks();
		Logger.overrideLogger(false);
		const module = await Test.createTestingModule({
			providers: [
				WeatherService,
				{ provide: REDIS_CLIENT, useValue: redis },
				{ provide: ConfigService, useValue: { get: (name: string) => SETTINGS[name] } },
			],
		}).compile();
		service = module.get(WeatherService);
	});

	it('returns cached data without calling the API', async () => {
		redis.get.mockResolvedValue(JSON.stringify(PARIS));

		expect(await service.getWeather('Paris')).toEqual(PARIS);
		expect(redis.get).toHaveBeenCalledWith('weather:paris');
		expect(request).not.toHaveBeenCalled();
	});

	it('fetches missing data and caches it for 12 hours', async () => {
		redis.get.mockResolvedValue(null);
		request.mockResolvedValue({ data: PARIS });

		expect(await service.getWeather('../New York')).toEqual(PARIS);
		expect(request.mock.calls[0][0]).toBe('http://api.weather.com/..%2FNew%20York');
		expect(redis.set).toHaveBeenCalledWith('weather:../new york', JSON.stringify(PARIS), 'EX', 43200);
	});

	it('does not cache a failed request', async () => {
		redis.get.mockResolvedValue(null);
		request.mockRejectedValue(new Error('Request failed with status code 429'));

		await expect(service.getWeather('Paris')).rejects.toThrow(InternalServerErrorException);
		expect(redis.set).not.toHaveBeenCalled();
	});
});
